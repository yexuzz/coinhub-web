package errs

// 错误码
// 501001001 前三位对应http状态码 中间三位定义系统内部服务 后三位系统定义
// 通用模块:000
// 用户模块:001
// jwt模块:002
// code模块:003
// 操作记录模块:004

// 通用模块:000
const (
	SuccessCode   = 200000000
	InternalParam = 400000000
)

// 用户模块:001
const (
	UserInternalServerError      = 500001001 //系统内部错误
	UserNotFound                 = 400001002 //用户不存在
	UserInvalidAccountOrPassword = 400001003 //用户账号或者密码错误
	UserInvalidPhone             = 400001004 //手机号码格式错误
	UserAlreadyExists            = 400001005 //用户已存在
	UserInvalidConfirmPassword   = 400001006 //两次密码不一致
)

// jwt模块:002
const (
	JwtInternalServerError = 500002001 //系统内部错误
)

// code模块:003
const (
	CodeInternalServerError = 500003001 //系统内部错误
	CodeSendTooMany         = 400003002 //验证码发送太频繁
	CodeVerifyTooManyTimes  = 400003003 //验证失败次数太多，稍后重试
	CodeVerifyFailed        = 400003004 //验证失败
)

// 操作记录模块:004
const (
	OperationRecordInternalServerError = 500004001 //系统内部错误
)

// 帖子模块:005
const (
	PostInternalServerError = 500005001
	PostNotfound            = 400005002 //帖子不存在
)
