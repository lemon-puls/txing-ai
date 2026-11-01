package global

type Code int

const (
	CodeSuccess = iota
	CodeServerInternalError
	CodeInvalidParams
	CodeNotFound
	CodeNotLogin
	CodeNotPermission
	// 博客密码访问：需要访问令牌 / 密码错误
	CodeBlogPasswordRequired
	CodeBlogPasswordInvalid
)

var MsgMap = map[Code]string{
	CodeSuccess:              "success",
	CodeServerInternalError:  "server internal error",
	CodeInvalidParams:        "invalid params",
	CodeNotFound:             "not found",
	CodeNotLogin:             "not login",
	CodeNotPermission:        "not permission",
	CodeBlogPasswordRequired: "blog password required",
	CodeBlogPasswordInvalid:  "blog password invalid",
}

// code to msg
func (code Code) ToMsg() string {
	msg, ok := MsgMap[code]
	if !ok {
		msg = MsgMap[CodeServerInternalError]
	}
	return msg
}
