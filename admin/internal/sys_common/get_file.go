package syscommon

import (
	"errors"
	"path/filepath"
	"pkg/conf"
	"pkg/errs"
	"strings"

	"github.com/labstack/echo/v5"
)

var allowedFileDirs = map[string]bool{
	"avatar": true,
	"export": true,
	"oper":   true,
}

// @Summary		公共接口_获取文件
// @Description	获取文件
// @Tags			SysCommonApi
// @Security		ApiKeyAuth
// @Produce		octet-stream
// @Param			dir	path		string	true	"文件夹"
// @Param			obj	path		string	true	"文件名"
// @Success		200	{file}		file	"文件内容"
// @Router			/sys_common/get_file/{dir}/{obj} [get]
func GetFile(c *echo.Context) error {
	dir := strings.TrimSpace(c.Param("dir"))
	obj := strings.TrimSpace(c.Param("obj"))
	if dir == "" || obj == "" {
		return errs.Args(errors.New("文件夹或文件名不能为空"))
	}
	if !allowedFileDirs[dir] {
		return errs.Args(errors.New("不允许访问该目录"))
	}
	if filepath.IsAbs(obj) {
		return errs.Args(errors.New("非法路径"))
	}

	basePath, err := filepath.Abs(filepath.Join(conf.File.Local, dir))
	if err != nil {
		return errs.Sys(err)
	}
	absPath, err := filepath.Abs(filepath.Join(basePath, filepath.Clean(obj)))
	if err != nil {
		return errs.Sys(err)
	}
	if !isPathUnder(basePath, absPath) {
		return errs.Args(errors.New("非法路径"))
	}
	return c.Attachment(absPath, filepath.Base(obj))
}

func isPathUnder(basePath, targetPath string) bool {
	rel, err := filepath.Rel(basePath, targetPath)
	if err != nil {
		return false
	}
	return rel == "." || (!filepath.IsAbs(rel) && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}
