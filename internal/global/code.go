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
	// 博客编辑冲突：文章在别处被修改（自动保存/多标签页）
	CodeBlogEditConflict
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
	CodeBlogEditConflict:     "blog edit conflict",
}

// code to msg
func (code Code) ToMsg() string {
	msg, ok := MsgMap[code]
	if !ok {
		msg = MsgMap[CodeServerInternalError]
	}
	return msg
}
