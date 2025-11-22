package tencent

import (
	"context"
	"fmt"
	sms "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/sms/v20210111"
	mySms "github.com/yexuzz/coinhub-web/internal/service/sms"
	"github.com/yexuzz/ekit"
	"github.com/yexuzz/ekit/slice"
)

type Service struct {
	appID     *string
	signature *string
	client    *sms.Client
}

func NewService(client *sms.Client, appID string, signature string) *Service {
	return &Service{
		appID:     ekit.ToPtr[string](appID),
		signature: ekit.ToPtr[string](signature),
		client:    client,
	}
}

// Send 发送，biz代表的就是tplID
func (s *Service) Send(ctx context.Context, biz string, args []mySms.NamedArg, numbers ...string) error {
	req := sms.NewSendSmsRequest()
	req.SmsSdkAppId = s.appID
	req.SignName = s.signature
	req.TemplateId = ekit.ToPtr[string](biz)
	req.PhoneNumberSet = s.toStringPtrSlice(numbers)
	req.TemplateParamSet = slice.Map(args, func(idx int, src mySms.NamedArg) *string {
		return &src.Val
	})
	resp, err := s.client.SendSms(req)
	if err != nil {
		return err
	}

	for _, status := range resp.Response.SendStatusSet {
		if status.Code == nil || *(status.Code) != "OK" {
			return fmt.Errorf("发送短信失败 %s，%s", *status.Code, *status.Message)
		}
	}
	return nil
}

func (s *Service) toStringPtrSlice(src []string) []*string {
	return slice.Map[string, *string](src, func(idx int, src string) *string {
		return &src
	})
}
