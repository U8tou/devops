package validator

import (
	"regexp"

	"github.com/go-playground/validator/v10"
)

// DefaultValidator 全局单例，复用以减少分配、利用结构体缓存
var DefaultValidator = validator.New()

func init() {
	mobile := regexp.MustCompile(`^1[3-9][0-9]{9}$`)
	if err := DefaultValidator.RegisterValidation("mobile_cn", func(field validator.FieldLevel) bool {
		// 传入区号字段时，仅对默认区号和中国大陆号码校验 11 位手机号格式。
		if field.Param() != "" {
			area, _, _, ok := field.GetStructFieldOK2()
			if ok && area.String() != "" && area.String() != "+86" && area.String() != "86" {
				return true
			}
		}
		return mobile.MatchString(field.Field().String())
	}); err != nil {
		panic(err)
	}
}

// Struct 校验结构体，等价于 DefaultValidator.Struct(s)
func Struct(s interface{}) error {
	return DefaultValidator.Struct(s)
}
