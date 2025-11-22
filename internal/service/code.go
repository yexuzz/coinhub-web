package service

import (
	"context"
	"fmt"
	"github.com/yexuzz/coinhub-web/internal/repository"
	"github.com/yexuzz/coinhub-web/internal/service/sms"
	"math/rand"
)

const (
	codeTplId = "11"
)

var ErrSendCodeTooMany = repository.ErrSendCodeTooMany
var ErrCodeVerifyTooManyTimes = repository.ErrCodeVerifyTooManyTimes

type CodeService interface {
	Send(ctx context.Context, biz string, phone string) error
	Verify(ctx context.Context, biz, phone, inputCodes string) (bool, error)
}
type codeService struct {
	codeRepo repository.CodeRepository
	smsSvc   sms.Service
}

func NewCodeService(codeRepo repository.CodeRepository, smsSvc sms.Service) CodeService {
	return &codeService{
		codeRepo: codeRepo,
		smsSvc:   smsSvc,
	}
}

// Send 生成一个随机验证码并发送
func (s *codeService) Send(ctx context.Context, biz string, phone string) error {
	code := s.generateCode()

	//存储验证码
	err := s.codeRepo.Store(ctx, biz, phone, code)
	if err != nil {
		return err
	}

	//发送出去
	return s.smsSvc.Send(ctx, codeTplId, []sms.NamedArg{{Val: code}}, phone)
}

func (s *codeService) Verify(ctx context.Context, biz, phone, inputCodes string) (bool, error) {
	return s.codeRepo.Verify(ctx, biz, phone, inputCodes)
}

func (s *codeService) generateCode() string {
	num := rand.Intn(1000000)
	return fmt.Sprintf("%06d", num)
}
