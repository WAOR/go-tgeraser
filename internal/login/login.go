package login

import (
	"context"
	"errors"
	"fmt"

	"github.com/en9inerd/go-pkgs/promptio"
	"github.com/gotd/td/telegram/auth"
	"github.com/gotd/td/tg"
)

const maxAuthAttempts = 3

// Authorize logs in interactively unless the session is already authorized.
func Authorize(ctx context.Context, api *auth.Client) error {
	status, err := api.Status(ctx)
	if err != nil {
		return fmt.Errorf("检查登录状态失败: %w", err)
	}
	if status.Authorized {
		return nil
	}

	phone, err := promptio.ReadLine(ctx, "请输入您的手机号（国际格式，例如 +8613800138000）: ")
	if err != nil {
		return err
	}

	sent, err := api.SendCode(ctx, phone, auth.SendCodeOptions{})
	if tg.IsAuthRestart(err) {
		sent, err = api.SendCode(ctx, phone, auth.SendCodeOptions{})
	}
	if err != nil {
		return fmt.Errorf("发送登录验证码失败: %w", err)
	}
	switch s := sent.(type) {
	case *tg.AuthSentCode:
		if err := describeCodeDelivery(s.Type); err != nil {
			return err
		}
		return signIn(ctx, api, phone, s.PhoneCodeHash)
	case *tg.AuthSentCodeSuccess:
		return nil
	default:
		return fmt.Errorf("收到意外的验证码发送响应: %T", sent)
	}
}

func signIn(ctx context.Context, api *auth.Client, phone, hash string) error {
	for attempt := 1; ; attempt++ {
		code, err := promptio.ReadLine(ctx, "请输入验证码: ")
		if err != nil {
			return err
		}

		_, err = api.SignIn(ctx, phone, code, hash)
		switch {
		case err == nil:
			return nil
		case errors.Is(err, auth.ErrPasswordAuthNeeded):
			return password(ctx, api)
		case tg.IsPhoneCodeInvalid(err) && attempt < maxAuthAttempts:
			fmt.Println("验证码无效，请重试。")
		default:
			return err
		}
	}
}

func password(ctx context.Context, api *auth.Client) error {
	for attempt := 1; ; attempt++ {
		pwd, err := promptio.ReadPassword(ctx, "已开启两步验证，请输入您的密码: ")
		if err != nil {
			return err
		}

		_, err = api.Password(ctx, pwd)
		switch {
		case err == nil:
			return nil
		case errors.Is(err, auth.ErrPasswordInvalid) && attempt < maxAuthAttempts:
			fmt.Println("密码错误，请重试。")
		default:
			return fmt.Errorf("两步验证密码登录失败: %w", err)
		}
	}
}

func describeCodeDelivery(t tg.AuthSentCodeTypeClass) error {
	switch t := t.(type) {
	case *tg.AuthSentCodeTypeApp:
		fmt.Println(`验证码已发送至您的 Telegram 客户端：请在其他已登录设备的「Telegram」官方服务对话中查看（非短信）。`)
	case *tg.AuthSentCodeTypeSMS, *tg.AuthSentCodeTypeSMSWord, *tg.AuthSentCodeTypeSMSPhrase, *tg.AuthSentCodeTypeFirebaseSMS:
		fmt.Println("验证码已通过短信发送。")
	case *tg.AuthSentCodeTypeCall:
		fmt.Println("您将接到一通语音电话以获取验证码。")
	case *tg.AuthSentCodeTypeFlashCall, *tg.AuthSentCodeTypeMissedCall:
		fmt.Println("您将接到一通来电，验证码为来电号码的最后几位数字。")
	case *tg.AuthSentCodeTypeEmailCode:
		fmt.Printf("验证码已发送至您的登录邮箱（%s）。\n", t.EmailPattern)
	case *tg.AuthSentCodeTypeFragmentSMS:
		fmt.Printf("验证码已发送至 Fragment：%s\n", t.URL)
	case *tg.AuthSentCodeTypeSetUpEmailRequired:
		return errors.New("Telegram 要求此账号设置登录邮箱：请先在官方 Telegram 客户端中设置（设置 > 隐私与安全），然后再重试")
	default:
		fmt.Printf("验证码已发送（%T）。\n", t)
	}
	return nil
}
