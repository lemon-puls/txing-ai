package utils

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"time"
	"txing-ai/internal/global"
	"txing-ai/internal/global/logging/log"

	"github.com/tencentyun/cos-go-sdk-v5"
	sts "github.com/tencentyun/qcloud-cos-sts-sdk/go"
	"go.uber.org/zap"
)

// 临时密钥
type TempCredential struct {
	SecretID     string
	SecretKey    string
	SessionToken string
	StartTime    int64
	ExpiredTime  int64
}

// COS 客户端
type COSClient struct {
	client *cos.Client
	config *global.CosConfig
}

// 上传文件
func (c *COSClient) PutFromURL(ctx context.Context, key string, url string) (string, error) {
	uploadResult, response, err := c.client.Object.PutFromURL(ctx, key, url, nil)
	if err != nil {
		log.Error("PutFromURL failed", zap.String("key", key), zap.String("url", url),
			zap.Any("uploadResult", uploadResult), zap.Any("response", response), zap.Error(err))
		return "", err
	}
	return uploadResult.Key, err
}

// 获取临时密钥
func (c *COSClient) GetTempCredential() (*TempCredential, error) {
	stsClient := sts.NewClient(
		// 通过环境变量获取密钥, os.Getenv 方法表示获取环境变量
		c.config.AccessKey, // 用户的 SecretId，建议使用子账号密钥，授权遵循最小权限指引，降低使用风险。子账号密钥获取可参考https://cloud.tencent.com/document/product/598/37140
		c.config.SecretKey, // 用户的 SecretKey，建议使用子账号密钥，授权遵循最小权限指引，降低使用风险。子账号密钥获取可参考https://cloud.tencent.com/document/product/598/37140
		nil,
		// sts.Host("sts.internal.tencentcloudapi.com"), // 设置域名, 默认域名sts.tencentcloudapi.com
		// sts.Scheme("http"),      // 设置协议, 默认为https，公有云sts获取临时密钥不允许走http，特殊场景才需要设置http
	)
	// 策略概述 https://cloud.tencent.com/document/product/436/18023
	opt := &sts.CredentialOptions{
		DurationSeconds: int64(time.Hour.Seconds()),
		Region:          c.config.Region,
		Policy: &sts.CredentialPolicy{
			Statement: []sts.CredentialPolicyStatement{
				{
					// 密钥的权限列表。简单上传和分片需要以下的权限，其他权限列表请看 https://cloud.tencent.com/document/product/436/31923
					Action: []string{
						// 简单上传
						"name/cos:PostObject",
						"name/cos:PutObject",
						// 删除对象
						"name/cos:DeleteObject",
						// 查询对象
						"name/cos:GetObject",
						"name/cos:HeadObject",
						// 分片上传
						"name/cos:InitiateMultipartUpload",
						"name/cos:ListMultipartUploads",
						"name/cos:ListParts",
						"name/cos:UploadPart",
						"name/cos:CompleteMultipartUpload",
						// 列出对象
						"name/cos:GetBucket",
						"name/cos:HeadBucket",
					},
					Effect: "allow",
					Resource: []string{
						// 这里改成允许的路径前缀，可以根据自己网站的用户登录态判断允许上传的具体路径，例子： a.jpg 或者 a/* 或者 * (使用通配符*存在重大安全风险, 请谨慎评估使用)
						// 存储桶的命名格式为 BucketName-APPID，此处填写的 bucket 必须为此格式
						//"qcs::cos:" + region + ":uid/" + appid + ":" + bucket + "/exampleobject",
						"*",
					},
					// 开始构建生效条件 condition
					// 关于 condition 的详细设置规则和COS支持的condition类型可以参考https://cloud.tencent.com/document/product/436/71306
					//Condition: map[string]map[string]interface{}{
					//	"ip_equal": map[string]interface{}{
					//		"qcs:ip": []string{
					//			"*",
					//		},
					//	},
					//},
				},
			},
		},
	}

	// 请求临时密钥
	resp, err := stsClient.GetCredential(opt)
	if err != nil {
		log.Error("GetCredential failed", zap.Error(err))
		return nil, err
	}

	return &TempCredential{
		SecretID:     resp.Credentials.TmpSecretID,
		SecretKey:    resp.Credentials.TmpSecretKey,
		SessionToken: resp.Credentials.SessionToken,
		StartTime:    time.Now().Unix(),
		ExpiredTime:  time.Now().Add(2 * time.Hour).Unix(),
	}, nil
}

// 创建 COS 客户端
func NewCOSClient(config *global.CosConfig) (*COSClient, error) {
	// 存储桶URL
	//bucketURL, err := url.Parse(fmt.Sprintf("https://%s.cos.%s.myqcloud.com", config.Bucket, config.Region))
	bucketURL, err := url.Parse(config.BaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse bucket url failed: %v", err)
	}

	// 服务URL
	serviceURL, err := url.Parse(fmt.Sprintf("https://cos.%s.myqcloud.com", config.Region))
	if err != nil {
		return nil, fmt.Errorf("parse service url failed: %v", err)
	}

	// 初始化客户端
	b := &cos.BaseURL{BucketURL: bucketURL, ServiceURL: serviceURL}
	client := cos.NewClient(b, &http.Client{
		Transport: &cos.AuthorizationTransport{
			SecretID:  config.AccessKey,
			SecretKey: config.SecretKey,
		},
	})

	return &COSClient{
		client: client,
		config: config,
	}, nil
}

// 生成文件上传预签名URL
func (c *COSClient) GenerateUploadPresignedURL(key string) (string, error) {
	ctx := context.Background()

	// 获取临时密钥
	//tempCred, err := c.GetTempCredential()
	//if err != nil {
	//	return "", fmt.Errorf("get temp credential failed: %v", err)
	//}

	//tak := tempCred.SecretID
	//tsk := tempCred.SecretKey
	//token := &URLToken{
	//	SessionToken: tempCred.SessionToken,
	//}
	//u, _ := url.Parse("https://examplebucket-1250000000.cos.ap-guangzhou.myqcloud.com")
	//b := &cos.BaseURL{BucketURL: u}
	//c := cos.NewClient(b, &http.Client{})

	// 方法2 通过 tag 设置 x-cos-security-token
	// 获取预签名
	presignedURL, err := c.client.Object.GetPresignedURL(ctx, http.MethodPut, key, c.config.AccessKey,
		c.config.SecretKey, c.config.SignExpire*time.Second, nil)
	if err != nil {
		log.Error("GetPresignedURL failed", zap.Error(err))
		return "", err
	}

	return presignedURL.String(), nil
}

// 通过 tag 的方式，用户可以将请求参数或者请求头部放进签名中。
type URLToken struct {
	SessionToken string `url:"x-cos-security-token,omitempty" header:"-"`
}

// 生成文件下载预签名URL
func (c *COSClient) GenerateDownloadPresignedURL(key string) (string, error) {

	if key == "" {
		return "", fmt.Errorf("key is empty")
	}

	// 如果非 COS 对象存储对象，则直接返回原路径
	if strings.HasPrefix(key, "https://") {
		return key, nil
	}

	ctx := context.Background()

	// 获取临时密钥
	//tempCred, err := c.GetTempCredential()
	//if err != nil {
	//	return "", fmt.Errorf("get temp credential failed: %v", err)
	//}

	// 使用临时密钥生成预签名URL
	//token := &URLToken{
	//	SessionToken: tempCred.SessionToken,
	//}

	// 注意：这里使用 GET 方法而不是 PUT 方法
	presignedURL, err := c.client.Object.GetPresignedURL(
		ctx,
		http.MethodGet, // 使用 GET 方法进行下载
		key,
		c.config.AccessKey, // TODO 经测试发现，这里若使用临时密钥，当使用的是自定义域名时，会出现签名错误问题，而使用子账号密钥则不会出现此问题，后面再进一步排查原因。
		c.config.SecretKey,
		c.config.SignExpire*time.Second,
		nil,
	)
	if err != nil {
		log.Error("GetPresignedURL failed", zap.Error(err))
		return "", err
	}

	// 把前面部分替换为 CDN 加速地址
	url := strings.Replace(presignedURL.String(), c.config.BaseURL, c.config.CDNURL, 1)

	return url, nil
}

// COSObjectMin 列表项（仅保留前端需要的字段）
type COSObjectMin struct {
	Key          string
	Size         int64
	LastModified time.Time
}

// ListObjects 列出指定前缀下的对象（最多 limit 条；marker 为续页游标）
func (c *COSClient) ListObjects(ctx context.Context, prefix, marker string, limit int) ([]COSObjectMin, string, error) {
	if limit <= 0 || limit > 1000 {
		limit = 100
	}
	opt := &cos.BucketGetOptions{
		Prefix:  prefix,
		Marker:  marker,
		MaxKeys: limit,
	}
	res, _, err := c.client.Bucket.Get(ctx, opt)
	if err != nil {
		return nil, "", err
	}
	items := make([]COSObjectMin, 0, len(res.Contents))
	for _, obj := range res.Contents {
		if strings.HasSuffix(obj.Key, "/") {
			continue
		}
		var mod time.Time
		if obj.LastModified != "" {
			if t, err := time.Parse(time.RFC3339, obj.LastModified); err == nil {
				mod = t
			}
		}
		items = append(items, COSObjectMin{Key: obj.Key, Size: obj.Size, LastModified: mod})
	}
	next := ""
	if res.IsTruncated {
		next = res.NextMarker
	}
	return items, next, nil
}

// PutObject 直接上传字节到 COS（生图结果落库用）
func (c *COSClient) PutObject(ctx context.Context, key string, data []byte, contentType string) error {
	opt := &cos.ObjectPutOptions{
		ObjectPutHeaderOptions: &cos.ObjectPutHeaderOptions{ContentType: contentType},
	}
	_, err := c.client.Object.Put(ctx, key, bytes.NewReader(data), opt)
	if err != nil {
		log.Error("PutObject failed", zap.String("key", key), zap.Error(err))
	}
	return err
}

// 删除文件
func (c *COSClient) DeleteObject(key string) error {
	ctx := context.Background()

	_, err := c.client.Object.Delete(ctx, key)
	if err != nil {
		return fmt.Errorf("delete object failed: %v", err)
	}

	return nil
}

// 批量删除文件
func (c *COSClient) DeleteObjects(keys []string) error {
	ctx := context.Background()

	obs := []cos.Object{}
	for _, key := range keys {
		obs = append(obs, cos.Object{Key: key})
	}

	opt := &cos.ObjectDeleteMultiOptions{
		Objects: obs,
		Quiet:   true,
	}

	_, _, err := c.client.Object.DeleteMulti(ctx, opt)
	if err != nil {
		return fmt.Errorf("batch delete objects failed: %v", err)
	}

	return nil
}

// 检查文件是否存在
func (c *COSClient) IsObjectExist(key string) (bool, error) {
	ctx := context.Background()

	_, err := c.client.Object.Head(ctx, key, nil)
	if err != nil {
		if cos.IsNotFoundError(err) {
			return false, nil
		}
		return false, fmt.Errorf("check object exist failed: %v", err)
	}

	return true, nil
}

// 获取文件大小
func (c *COSClient) GetObjectSize(key string) (int64, error) {
	ctx := context.Background()

	resp, err := c.client.Object.Head(ctx, key, nil)
	if err != nil {
		return 0, fmt.Errorf("get object size failed: %v", err)
	}

	return resp.ContentLength, nil
}

// ConvertObjectPath 将文件路径转换为存储至数据库中的路径
// 例如：https://www.example.com/exampleobject/1745647348066-761.jpg?q-sign-algorithm=sha1&q-ak=AKIDc6MDsKXWGm38z432-7823gGhv9D4jANM7e094m
// 转换为：exampleobject/1745647348066-761.jpg
func (c *COSClient) ConvertObjectPath(path string) string {
	// 只有是本系统 COS 的地址才需要转换，其他的地址不转换
	if !strings.HasPrefix(path, c.config.CDNURL) {
		return path
	}

	if path == "" {
		return ""
	}
	u, _ := url.Parse(path)
	return u.Path[1:]
}

// COSKeyFromURL 从完整 URL 中提取对象 key，用于兼容历史数据里直接存 URL 的情况
// Extract object key from a full URL (legacy rows stored signed URLs directly).
// 非 http(s) 地址视为已经是 key，原样返回
func COSKeyFromURL(raw string) string {
	if raw == "" {
		return ""
	}
	if !strings.HasPrefix(raw, "http://") && !strings.HasPrefix(raw, "https://") {
		return raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Path == "" {
		return ""
	}
	// EscapedPath 保留百分号编码，避免 url.Parse 解码导致 key 与对象不一致
	return strings.TrimPrefix(u.EscapedPath(), "/")
}

// OwnsURL 判断 URL 是否属于本桶（base_url / cdn_url 的域名）。
// 用于区分「我们自己的图片」与其他外链图片：只有前者需要现签。
func (c *COSClient) OwnsURL(raw string) bool {
	if c == nil || c.config == nil {
		return false
	}
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return false
	}
	host := strings.ToLower(u.Host)
	for _, base := range []string{c.config.BaseURL, c.config.CDNURL} {
		bu, err := url.Parse(base)
		if err != nil || bu.Host == "" {
			continue
		}
		if strings.ToLower(bu.Host) == host {
			return true
		}
	}
	return false
}

// CanonicalObjectURL 把对象 key 转成稳定地址（不带签名），存储正文/封面时使用；
// 读取时由 PresignURL 现签，避免签名过期写进正文。
func (c *COSClient) CanonicalObjectURL(key string) string {
	if c == nil || c.config == nil || strings.TrimSpace(key) == "" {
		return ""
	}
	base := strings.TrimSpace(c.config.CDNURL)
	if base == "" {
		base = strings.TrimSpace(c.config.BaseURL)
	}
	if base == "" {
		return ""
	}
	return strings.TrimRight(base, "/") + "/" + strings.TrimLeft(key, "/")
}

// PresignURL 本桶 URL 换成现签链接；其他 URL 原样返回。
// 签名失败时保留原值，避免把不可访问的裸 key 抛给前端。
func (c *COSClient) PresignURL(raw string) string {
	if !c.OwnsURL(raw) {
		return raw
	}
	key := COSKeyFromURL(raw)
	if key == "" {
		return raw
	}
	signed, err := c.GenerateDownloadPresignedURL(key)
	if err != nil || signed == "" {
		return raw
	}
	return signed
}

// CanonicalURL 本桶 URL 去掉签名参数（保留 host 与 path），用于落库。
// 这样正文里保存的是稳定地址，读取时再统一现签。
func (c *COSClient) CanonicalURL(raw string) string {
	if !c.OwnsURL(raw) {
		return raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	u.RawQuery = ""
	u.Fragment = ""
	return u.String()
}

// ConvertSliceFieldToPresignedURL 将切片中每个元素的指定字段转换为预签名URL
// slice: 要处理的切片
// fieldName: 要转换的字段名
// client: COS客户端实例
func ConvertSliceFieldToPresignedURL[T any](slice []T, fieldName string, client *COSClient) []T {
	if len(slice) == 0 {
		return slice
	}

	// 使用反射获取字段
	for i := range slice {
		item := &slice[i]
		v := reflect.ValueOf(item).Elem()

		// 获取字段
		field := v.FieldByName(fieldName)
		if !field.IsValid() || field.Kind() != reflect.String {
			continue
		}

		// 获取字段值
		value := field.String()
		if value == "" {
			continue
		}

		// 生成预签名URL
		presignedURL, err := client.GenerateDownloadPresignedURL(value)
		if err != nil {
			log.Error("generate presigned url failed",
				zap.String("field", fieldName),
				zap.String("value", value),
				zap.Error(err))
			continue
		}

		// 设置新值
		field.SetString(presignedURL)
	}

	return slice
}
