package errs

import "github.com/yexuzz/coinhub-web/pkg/ginx"

func NewResult(code int, message string) ginx.Result {
	return ginx.Result{
		Code:    code,
		Message: message,
	}
}

var (
	SuccessResult                            = ginx.Result{Code: SuccessCode, Message: "成功"}
	UserInternalServerErrorResult            = ginx.Result{Code: UserInternalServerError, Message: "系统错误"}
	JwtInternalServerErrorResult             = ginx.Result{Code: JwtInternalServerError, Message: "系统错误"}
	CodeInternalServerErrorResult            = ginx.Result{Code: CodeInternalServerError, Message: "系统错误"}
	OperationRecordInternalServerErrorResult = ginx.Result{Code: OperationRecordInternalServerError, Message: "系统错误"}
	PostInternalServerErrorResult            = ginx.Result{Code: PostInternalServerError, Message: "系统错误"}
)
