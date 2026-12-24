package devtools

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"admin/docs"
	"pkg/conf"
)

// MaybeRefreshSwagger 在开发环境自动执行 swag init，并将最新 swagger.json 热加载到运行时。
func MaybeRefreshSwagger() {
	if !isDevEnv() || isAutoSwagDisabled() {
		return
	}

	adminDir, err := findAdminRoot()
	if err != nil {
		fmt.Printf("❌ swagger init error: %v\n", err)
		return
	}

	if !swaggerStale(adminDir) {
		fmt.Println("✅ swagger ok!")
		return
	}

	if err := runSwagInit(adminDir); err != nil {
		fmt.Printf("❌ swagger init error: %v\n", err)
		return
	}

	if err := reloadSwaggerFromFile(adminDir); err != nil {
		fmt.Printf("❌ swagger reload error: %v\n", err)
		return
	}

	fmt.Println("✅ swagger ok!")
}

func isDevEnv() bool {
	return strings.EqualFold(strings.TrimSpace(conf.App.Env), "DEV")
}

func isAutoSwagDisabled() bool {
	v := strings.TrimSpace(os.Getenv("SHH_AUTO_SWAG"))
	return v == "0" || strings.EqualFold(v, "false")
}

func findAdminRoot() (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}

	dir := wd
	for {
		data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
		if err == nil && strings.Contains(string(data), "module admin") {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("未找到 admin 模块根目录")
		}
		dir = parent
	}
}

func swaggerStale(adminDir string) bool {
	docsJSON := filepath.Join(adminDir, "docs", "swagger.json")
	docsInfo, err := os.Stat(docsJSON)
	if err != nil {
		return true
	}

	var newest time.Time
	for _, dir := range swaggerSourceDirs(adminDir) {
		_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return nil
			}
			if d.IsDir() {
				switch d.Name() {
				case "docs", ".git", "dist", "devops_workspace":
					return filepath.SkipDir
				}
				if strings.HasPrefix(d.Name(), ".") {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(d.Name(), ".go") {
				return nil
			}
			if strings.Contains(path, string(filepath.Separator)+"docs"+string(filepath.Separator)) {
				return nil
			}
			info, statErr := d.Info()
			if statErr != nil {
				return nil
			}
			if info.ModTime().After(newest) {
				newest = info.ModTime()
			}
			return nil
		})
	}

	return newest.After(docsInfo.ModTime())
}

func swaggerSourceDirs(adminDir string) []string {
	dirs := []string{adminDir}
	for _, source := range []string{
		filepath.Join(adminDir, "..", "pkg", "resp"),
		filepath.Join(adminDir, "..", "system", "model"),
	} {
		dir := filepath.Clean(source)
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			dirs = append(dirs, dir)
		}
	}
	return dirs
}

func swagBin() (string, error) {
	if p, err := exec.LookPath("swag"); err == nil {
		return p, nil
	}
	out, err := exec.Command("go", "env", "GOPATH").Output()
	if err != nil {
		return "", err
	}
	p := filepath.Join(strings.TrimSpace(string(out)), "bin", "swag")
	if _, err := os.Stat(p); err != nil {
		return "", errors.New("未找到 swag，请执行: go install github.com/swaggo/swag/cmd/swag@latest")
	}
	return p, nil
}

func runSwagInit(adminDir string) error {
	bin, err := swagBin()
	if err != nil {
		return err
	}

	var out bytes.Buffer
	cmd := exec.Command(
		bin,
		"init",
		"-g", "cmd/main.go",
		"-o", "docs",
		"-d", ".,../pkg/resp,../system/model",
		"--parseInternal",
	)
	cmd.Dir = adminDir
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		if msg := strings.TrimSpace(out.String()); msg != "" {
			return fmt.Errorf("%w: %s", err, msg)
		}
		return err
	}
	return nil
}

func reloadSwaggerFromFile(adminDir string) error {
	raw, err := os.ReadFile(filepath.Join(adminDir, "docs", "swagger.json"))
	if err != nil {
		return err
	}

	patched, err := patchSwaggerJSON(raw)
	if err != nil {
		return err
	}

	docs.SwaggerInfo.SwaggerTemplate = string(patched)
	docs.SwaggerInfo.LeftDelim = "{{"
	docs.SwaggerInfo.RightDelim = "}}"
	return nil
}

func patchSwaggerJSON(raw []byte) ([]byte, error) {
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}

	info, ok := doc["info"].(map[string]any)
	if !ok {
		info = map[string]any{}
		doc["info"] = info
	}
	info["title"] = conf.App.Name
	info["description"] = "接口文档"
	info["version"] = conf.App.Version
	doc["host"] = fmt.Sprintf("localhost:%d", conf.App.Port)
	doc["basePath"] = conf.App.BaseUrl
	doc["schemes"] = []string{"http", "https"}

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(doc); err != nil {
		return nil, err
	}
	return bytes.TrimSpace(buf.Bytes()), nil
}
