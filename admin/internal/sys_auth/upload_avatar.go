package sysauth

import (
	"bytes"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"pkg/auth"
	"pkg/conf"
	"pkg/constx"
	"pkg/errs"
	r "pkg/resp"
	"pkg/tools/datacv"
	"strconv"
	"strings"
	sysauth "system/impl/sys_auth"
	"time"

	"github.com/labstack/echo/v5"
)

const (
	avatarMaxSize   = 5 << 20 // 5MB
	avatarFormField = "file"
)

var allowedAvatarTypes = map[string]bool{
	"image/jpeg": true, "image/jpg": true, "image/png": true,
	"image/gif": true, "image/webp": true,
}

var allowedAvatarExts = map[string]bool{
	".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true,
}

// @Summary		系统认证_上传个人头像
// @Description	当前登录用户上传头像图片，支持 jpg/png/gif/webp，最大 5MB
// @Tags			SysAuthApi
// @Security		ApiKeyAuth
// @Accept			multipart/form-data
// @Produce		json
// @Param			file	formData	file	true	"头像图片"
// @Success		200		{object}	r.MyResp{data=UploadAvatarResp}	"Success"
// @Failure		500		{object}	r.MyResp	"Failure"
// @Router			/sys_auth/avatar [post]
func UploadAvatar(c *echo.Context) error {
	loginId, err := constx.GetLoginId(c)
	if err != nil {
		return err
	}
	req := c.Request()
	req.Body = http.MaxBytesReader(c.Response(), req.Body, avatarMaxSize+1024)

	file, err := c.FormFile(avatarFormField)
	if err != nil {
		return errs.Args(err)
	}

	contentType := file.Header.Get("Content-Type")
	if !allowedAvatarTypes[contentType] {
		return errs.New("仅支持 jpg、png、gif、webp 格式图片")
	}
	if file.Size > avatarMaxSize {
		return errs.New("图片大小不能超过 5MB")
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext == "" {
		ext = ".jpg"
	}
	if !allowedAvatarExts[ext] {
		return errs.New("仅支持 jpg、png、gif、webp 扩展名")
	}
	fileName := strconv.FormatInt(loginId, 10) + "_" + strconv.FormatInt(time.Now().UnixNano(), 10) + ext
	dir := filepath.Join(conf.File.Local, "avatar")
	if err = os.MkdirAll(dir, 0755); err != nil {
		return errs.Sys(err)
	}
	savePath := filepath.Join(dir, fileName)
	src, err := file.Open()
	if err != nil {
		return errs.Sys(err)
	}
	defer src.Close()
	header := make([]byte, 512)
	n, readErr := io.ReadFull(src, header)
	if readErr != nil && readErr != io.ErrUnexpectedEOF && readErr != io.EOF {
		return errs.Sys(readErr)
	}
	detectedType := http.DetectContentType(header[:n])
	if !allowedAvatarTypes[detectedType] {
		return errs.New("浠呮敮鎸?jpg銆乸ng銆乬if銆亀ebp 鏍煎紡鍥剧墖")
	}
	body := io.MultiReader(bytes.NewReader(header[:n]), src)
	dst, err := os.Create(savePath)
	if err != nil {
		return errs.Sys(err)
	}
	defer dst.Close()
	written, err := io.Copy(dst, io.LimitReader(body, avatarMaxSize+1))
	if err != nil {
		return errs.Sys(err)
	}
	if written > avatarMaxSize {
		_ = dst.Close()
		_ = os.Remove(savePath)
		return errs.New("鍥剧墖澶у皬涓嶈兘瓒呰繃 5MB")
	}

	// 存库使用相对路径，便于前端拼接 baseUrl
	avatarPath := "avatar/" + fileName
	sysAuthImpl := sysauth.Impl()
	if err = sysAuthImpl.UpdateAvatar(c.Request().Context(), datacv.IntToStr(loginId), avatarPath); err != nil {
		return err
	}
	// 同步更新 session，供 IM 聊天室等使用
	_ = auth.SetSess(c.Request().Context(), datacv.IntToStr(loginId), map[string]any{"avatar": avatarPath})

	return r.Resp(c, UploadAvatarResp{Avatar: conf.FileUrl(avatarPath)})
}
