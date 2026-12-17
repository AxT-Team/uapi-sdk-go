package uapi

import (
	"bytes"
	"strings"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"time"
	"sync"

	"github.com/valyala/fasthttp"
)

type Client struct {
	baseURL string
	token   string
	cli     *fasthttp.Client
	disableCache bool
	mu      sync.RWMutex
	lastResponseMeta *ResponseMeta
}

type ClientOptions struct {
	DisableCache bool
}

func New(baseURL, token string) *Client {
	return NewWithOptions(baseURL, token, nil)
}

func NewWithOptions(baseURL, token string, opts *ClientOptions) *Client {
	client := &Client{ baseURL: normalizeBaseURL(baseURL), token: token, cli: &fasthttp.Client{} }
	if opts != nil {
		client.disableCache = opts.DisableCache
	}
	return client
}

func normalizeBaseURL(baseURL string) string {
	normalized := strings.TrimRight(baseURL, "/")
	return strings.TrimSuffix(normalized, "/api/v1")
}

func (c *Client) setLastResponseMeta(meta *ResponseMeta) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.lastResponseMeta = meta
}

func (c *Client) LastResponseMeta() *ResponseMeta {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.lastResponseMeta
}

func parseOptionalBool(v any) (bool, bool) {
	switch value := v.(type) {
	case bool:
		return value, true
	case string:
		switch strings.ToLower(strings.TrimSpace(value)) {
		case "1", "true", "yes", "on":
			return true, true
		case "0", "false", "no", "off":
			return false, true
		}
	case int:
		return value != 0, true
	case int8:
		return value != 0, true
	case int16:
		return value != 0, true
	case int32:
		return value != 0, true
	case int64:
		return value != 0, true
	case uint:
		return value != 0, true
	case uint8:
		return value != 0, true
	case uint16:
		return value != 0, true
	case uint32:
		return value != 0, true
	case uint64:
		return value != 0, true
	case float32:
		return value != 0, true
	case float64:
		return value != 0, true
	}
	return false, false
}

func (c *Client) applyCacheControl(method string, q map[string]string, disableCache *bool) map[string]string {
	if strings.ToUpper(method) != "GET" {
		return q
	}
	if _, ok := q["_t"]; ok {
		return q
	}
	effectiveDisableCache := c.disableCache
	if disableCache != nil {
		effectiveDisableCache = *disableCache
	}
	if !effectiveDisableCache {
		return q
	}
	if q == nil {
		q = map[string]string{}
	}
	q["_t"] = fmt.Sprint(time.Now().UnixMilli())
	return q
}

func (c *Client) do(method, path string, q map[string]string, body any, disableCache *bool) (any, error) {
	url := c.baseURL + path
	req := fasthttp.AcquireRequest()
	resp := fasthttp.AcquireResponse()
	defer fasthttp.ReleaseRequest(req); defer fasthttp.ReleaseResponse(resp)

	req.SetRequestURI(url)
	q = c.applyCacheControl(method, q, disableCache)
	if len(q) > 0 {
		query := req.URI().QueryArgs()
		for k, v := range q {
			if k == "" {
				continue
			}
			query.Set(k, v)
		}
	}
	req.Header.SetMethod(method)
	req.Header.Set("Content-Type", "application/json")
	if c.token != "" { req.Header.Set("Authorization", "Bearer "+c.token) }
	if body != nil {
		b, _ := json.Marshal(body)
		req.SetBody(b)
	}

	if err := c.cli.DoTimeout(req, resp, 15*time.Second); err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	status := resp.StatusCode()
	meta := extractMetaFromHeaders(&resp.Header)
	c.setLastResponseMeta(meta)
	if status >= 400 {
		return nil, mapError(status, resp.Body(), &resp.Header)
	}
	ct := string(resp.Header.ContentType())
	if strings.HasPrefix(ct, "application/json") {
		var v any
		if err := json.Unmarshal(resp.Body(), &v); err == nil { return v, nil }
	}
	return resp.Body(), nil
}

func stringifyFormValue(v any) string {
	if value, ok := v.(bool); ok {
		if value {
			return "true"
		}
		return "false"
	}
	return fmt.Sprint(v)
}

func writeMultipartFile(writer *multipart.Writer, fieldName string, value any) error {
	switch typed := value.(type) {
	case string:
		content, err := os.ReadFile(typed)
		if err != nil {
			return fmt.Errorf("read file %q: %w", typed, err)
		}
		part, err := writer.CreateFormFile(fieldName, filepath.Base(typed))
		if err != nil {
			return err
		}
		_, err = part.Write(content)
		return err
	case []byte:
		part, err := writer.CreateFormFile(fieldName, "upload.bin")
		if err != nil {
			return err
		}
		_, err = part.Write(typed)
		return err
	case io.Reader:
		content, err := io.ReadAll(typed)
		if err != nil {
			return err
		}
		part, err := writer.CreateFormFile(fieldName, "upload.bin")
		if err != nil {
			return err
		}
		_, err = part.Write(content)
		return err
	default:
		return fmt.Errorf("unsupported multipart file value for %s: %T", fieldName, value)
	}
}

func (c *Client) doMultipart(method, path string, q map[string]string, body map[string]any, disableCache *bool, fileFields ...string) (any, error) {
	url := c.baseURL + path
	req := fasthttp.AcquireRequest()
	resp := fasthttp.AcquireResponse()
	defer fasthttp.ReleaseRequest(req); defer fasthttp.ReleaseResponse(resp)

	req.SetRequestURI(url)
	q = c.applyCacheControl(method, q, disableCache)
	if len(q) > 0 {
		query := req.URI().QueryArgs()
		for k, v := range q {
			if k == "" {
				continue
			}
			query.Set(k, v)
		}
	}
	req.Header.SetMethod(method)
	if c.token != "" { req.Header.Set("Authorization", "Bearer "+c.token) }

	fileFieldSet := make(map[string]struct{}, len(fileFields))
	for _, name := range fileFields {
		fileFieldSet[name] = struct{}{}
	}

	var payload bytes.Buffer
	writer := multipart.NewWriter(&payload)
	for key, value := range body {
		if value == nil {
			continue
		}
		if _, isFile := fileFieldSet[key]; isFile {
			if err := writeMultipartFile(writer, key, value); err != nil {
				return nil, err
			}
			continue
		}
		if err := writer.WriteField(key, stringifyFormValue(value)); err != nil {
			return nil, err
		}
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.SetBody(payload.Bytes())

	if err := c.cli.DoTimeout(req, resp, 15*time.Second); err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	status := resp.StatusCode()
	meta := extractMetaFromHeaders(&resp.Header)
	c.setLastResponseMeta(meta)
	if status >= 400 {
		return nil, mapError(status, resp.Body(), &resp.Header)
	}
	ct := string(resp.Header.ContentType())
	if strings.HasPrefix(ct, "application/json") {
		var v any
		if err := json.Unmarshal(resp.Body(), &v); err == nil { return v, nil }
	}
	return resp.Body(), nil
}

// Facade by tag
type AiAndModelsApi struct { c *Client }
func (c *Client) AiAndModels() *AiAndModelsApi { return &AiAndModelsApi{c: c} }
// 查询 AI 模型列表
func (api *AiAndModelsApi) GetAiModels(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["q"]; ok { q["q"] = fmt.Sprint(v) }
	if v, ok := args["provider"]; ok { q["provider"] = fmt.Sprint(v) }
	if v, ok := args["type"]; ok { q["type"] = fmt.Sprint(v) }
	if v, ok := args["modality"]; ok { q["modality"] = fmt.Sprint(v) }
	if v, ok := args["capability"]; ok { q["capability"] = fmt.Sprint(v) }
	if v, ok := args["sort"]; ok { q["sort"] = fmt.Sprint(v) }
	if v, ok := args["order"]; ok { q["order"] = fmt.Sprint(v) }
	if v, ok := args["page"]; ok { q["page"] = fmt.Sprint(v) }
	if v, ok := args["limit"]; ok { q["limit"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/ai/models"
	return api.c.do("GET", path, q, nil, disableCache)
}
type BillingApi struct { c *Client }
func (c *Client) Billing() *BillingApi { return &BillingApi{c: c} }
// 查询账户余额与配额快照
func (api *BillingApi) GetBillingBalance(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/billing/balance"
	return api.c.do("GET", path, q, nil, disableCache)
}
type ClipzyZaiXianJianTieBanApi struct { c *Client }
func (c *Client) ClipzyZaiXianJianTieBan() *ClipzyZaiXianJianTieBanApi { return &ClipzyZaiXianJianTieBanApi{c: c} }
// 步骤2 (方法一): 获取加密数据
func (api *ClipzyZaiXianJianTieBanApi) GetClipzyGet(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["id"]; ok { q["id"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/api/get"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 步骤2 (方法二): 获取原始文本
func (api *ClipzyZaiXianJianTieBanApi) GetClipzyRaw(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["key"]; ok { q["key"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/api/raw/{id}"
	if v, ok := args["id"]; ok { path = strings.ReplaceAll(path, "{"+"id"+"}", fmt.Sprint(v)) }
	return api.c.do("GET", path, q, nil, disableCache)
}
// 步骤1：上传加密数据
func (api *ClipzyZaiXianJianTieBanApi) PostClipzyStore(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/api/store"
	body := make(map[string]any)
	if v, ok := args["compressedData"]; ok { body["compressedData"] = v }
	if v, ok := args["ttl"]; ok { body["ttl"] = v }
	if len(body) == 0 {
		return api.c.do("POST", path, q, nil, disableCache)
	}
	return api.c.do("POST", path, q, body, disableCache)
}
type ConvertApi struct { c *Client }
func (c *Client) Convert() *ConvertApi { return &ConvertApi{c: c} }
// 时间戳转换
func (api *ConvertApi) GetConvertUnixtime(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["time"]; ok { q["time"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/convert/unixtime"
	return api.c.do("GET", path, q, nil, disableCache)
}
// JSON 格式化
func (api *ConvertApi) PostConvertJson(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/convert/json"
	body := make(map[string]any)
	if v, ok := args["content"]; ok { body["content"] = v }
	if len(body) == 0 {
		return api.c.do("POST", path, q, nil, disableCache)
	}
	return api.c.do("POST", path, q, body, disableCache)
}
type DailyApi struct { c *Client }
func (c *Client) Daily() *DailyApi { return &DailyApi{c: c} }
// 每日新闻图
func (api *DailyApi) GetDailyNewsImage(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/daily/news-image"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 每日单词
func (api *DailyApi) GetDailyWord(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["lang"]; ok { q["lang"] = fmt.Sprint(v) }
	if v, ok := args["category"]; ok { q["category"] = fmt.Sprint(v) }
	if v, ok := args["count"]; ok { q["count"] = fmt.Sprint(v) }
	if v, ok := args["date"]; ok { q["date"] = fmt.Sprint(v) }
	if v, ok := args["seed"]; ok { q["seed"] = fmt.Sprint(v) }
	if v, ok := args["example"]; ok { q["example"] = fmt.Sprint(v) }
	if v, ok := args["phonetic"]; ok { q["phonetic"] = fmt.Sprint(v) }
	if v, ok := args["define"]; ok { q["define"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/daily/word"
	return api.c.do("GET", path, q, nil, disableCache)
}
type DictionaryApi struct { c *Client }
func (c *Client) Dictionary() *DictionaryApi { return &DictionaryApi{c: c} }
// 单词发音
func (api *DictionaryApi) GetDictionaryAudio(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["word"]; ok { q["word"] = fmt.Sprint(v) }
	if v, ok := args["accent"]; ok { q["accent"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/dictionary/audio"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 单词查询
func (api *DictionaryApi) GetDictionaryLookup(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["word"]; ok { q["word"] = fmt.Sprint(v) }
	if v, ok := args["lang"]; ok { q["lang"] = fmt.Sprint(v) }
	if v, ok := args["engine"]; ok { q["engine"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/dictionary/lookup"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 词典推荐语
func (api *DictionaryApi) GetDictionarySuggest(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["q"]; ok { q["q"] = fmt.Sprint(v) }
	if v, ok := args["limit"]; ok { q["limit"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/dictionary/suggest"
	return api.c.do("GET", path, q, nil, disableCache)
}
type FoodApi struct { c *Client }
func (c *Client) Food() *FoodApi { return &FoodApi{c: c} }
// 食材搜索
func (api *FoodApi) GetFoodIngredient(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["keyword"]; ok { q["keyword"] = fmt.Sprint(v) }
	if v, ok := args["page"]; ok { q["page"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/food/ingredient"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 食材营养详情
func (api *FoodApi) GetFoodIngredientDetail(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["name"]; ok { q["name"] = fmt.Sprint(v) }
	if v, ok := args["code"]; ok { q["code"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/food/ingredient/detail"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 菜谱搜索
func (api *FoodApi) GetFoodRecipe(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["keyword"]; ok { q["keyword"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/food/recipe"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 菜谱详情
func (api *FoodApi) GetFoodRecipeDetail(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["id"]; ok { q["id"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/food/recipe/detail"
	return api.c.do("GET", path, q, nil, disableCache)
}
type GameApi struct { c *Client }
func (c *Client) Game() *GameApi { return &GameApi{c: c} }
// Epic 免费游戏
func (api *GameApi) GetGameEpicFree(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/game/epic-free"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 查询 MC 基岩版服务器
func (api *GameApi) GetGameMinecraftBedrockstatus(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["server"]; ok { q["server"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/game/minecraft/bedrockstatus"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 查询 MC 曾用名
func (api *GameApi) GetGameMinecraftHistoryid(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["name"]; ok { q["name"] = fmt.Sprint(v) }
	if v, ok := args["uuid"]; ok { q["uuid"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/game/minecraft/historyid"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 搜索 MC Mod/插件
func (api *GameApi) GetGameMinecraftMods(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["query"]; ok { q["query"] = fmt.Sprint(v) }
	if v, ok := args["source"]; ok { q["source"] = fmt.Sprint(v) }
	if v, ok := args["type"]; ok { q["type"] = fmt.Sprint(v) }
	if v, ok := args["limit"]; ok { q["limit"] = fmt.Sprint(v) }
	if v, ok := args["enrich"]; ok { q["enrich"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/game/minecraft/mods"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 查询 MC 服务器
func (api *GameApi) GetGameMinecraftServerstatus(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["server"]; ok { q["server"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/game/minecraft/serverstatus"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 查询 MC 玩家
func (api *GameApi) GetGameMinecraftUserinfo(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["username"]; ok { q["username"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/game/minecraft/userinfo"
	return api.c.do("GET", path, q, nil, disableCache)
}
// Minecraft 最新版本
func (api *GameApi) GetGameMinecraftVersion(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/game/minecraft/version"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 查询 Steam 游戏服务器
func (api *GameApi) GetGameSteamServers(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["appid"]; ok { q["appid"] = fmt.Sprint(v) }
	if v, ok := args["name"]; ok { q["name"] = fmt.Sprint(v) }
	if v, ok := args["limit"]; ok { q["limit"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/game/steam/servers"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 查询 Steam 用户
func (api *GameApi) GetGameSteamSummary(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["steamid"]; ok { q["steamid"] = fmt.Sprint(v) }
	if v, ok := args["id"]; ok { q["id"] = fmt.Sprint(v) }
	if v, ok := args["id3"]; ok { q["id3"] = fmt.Sprint(v) }
	if v, ok := args["key"]; ok { q["key"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/game/steam/summary"
	return api.c.do("GET", path, q, nil, disableCache)
}
type ImageApi struct { c *Client }
func (c *Client) Image() *ImageApi { return &ImageApi{c: c} }
// 获取Gravatar头像
func (api *ImageApi) GetAvatarGravatar(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["email"]; ok { q["email"] = fmt.Sprint(v) }
	if v, ok := args["hash"]; ok { q["hash"] = fmt.Sprint(v) }
	if v, ok := args["s"]; ok { q["s"] = fmt.Sprint(v) }
	if v, ok := args["d"]; ok { q["d"] = fmt.Sprint(v) }
	if v, ok := args["r"]; ok { q["r"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/avatar/gravatar"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 获取必应每日壁纸
func (api *ImageApi) GetImageBingDaily(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["date"]; ok { q["date"] = fmt.Sprint(v) }
	if v, ok := args["random"]; ok { q["random"] = fmt.Sprint(v) }
	if v, ok := args["resolution"]; ok { q["resolution"] = fmt.Sprint(v) }
	if v, ok := args["market"]; ok { q["market"] = fmt.Sprint(v) }
	if v, ok := args["format"]; ok { q["format"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/image/bing-daily"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 查询必应壁纸历史
func (api *ImageApi) GetImageBingDailyHistory(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["date"]; ok { q["date"] = fmt.Sprint(v) }
	if v, ok := args["resolution"]; ok { q["resolution"] = fmt.Sprint(v) }
	if v, ok := args["page"]; ok { q["page"] = fmt.Sprint(v) }
	if v, ok := args["page_size"]; ok { q["page_size"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/image/bing-daily/history"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 生成摸摸头GIF (QQ号)
func (api *ImageApi) GetImageMotou(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["qq"]; ok { q["qq"] = fmt.Sprint(v) }
	if v, ok := args["bg_color"]; ok { q["bg_color"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/image/motou"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 生成二维码
func (api *ImageApi) GetImageQrcode(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["text"]; ok { q["text"] = fmt.Sprint(v) }
	if v, ok := args["size"]; ok { q["size"] = fmt.Sprint(v) }
	if v, ok := args["format"]; ok { q["format"] = fmt.Sprint(v) }
	if v, ok := args["transparent"]; ok { q["transparent"] = fmt.Sprint(v) }
	if v, ok := args["fgcolor"]; ok { q["fgcolor"] = fmt.Sprint(v) }
	if v, ok := args["bgcolor"]; ok { q["bgcolor"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/image/qrcode"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 图片转 Base64
func (api *ImageApi) GetImageTobase64(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["url"]; ok { q["url"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/image/tobase64"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 无损压缩图片
func (api *ImageApi) PostImageCompress(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["level"]; ok { q["level"] = fmt.Sprint(v) }
	if v, ok := args["format"]; ok { q["format"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/image/compress"
	body := make(map[string]any)
	if v, ok := args["file"]; ok { body["file"] = v }
	return api.c.doMultipart("POST", path, q, body, disableCache, "file")
}
// 解码并缩放图片
func (api *ImageApi) PostImageDecode(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["width"]; ok { q["width"] = fmt.Sprint(v) }
	if v, ok := args["height"]; ok { q["height"] = fmt.Sprint(v) }
	if v, ok := args["max_width"]; ok { q["max_width"] = fmt.Sprint(v) }
	if v, ok := args["max_height"]; ok { q["max_height"] = fmt.Sprint(v) }
	if v, ok := args["format"]; ok { q["format"] = fmt.Sprint(v) }
	if v, ok := args["color_mode"]; ok { q["color_mode"] = fmt.Sprint(v) }
	if v, ok := args["fit"]; ok { q["fit"] = fmt.Sprint(v) }
	if v, ok := args["background"]; ok { q["background"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/image/decode"
	body := make(map[string]any)
	if v, ok := args["file"]; ok { body["file"] = v }
	if v, ok := args["url"]; ok { body["url"] = v }
	return api.c.doMultipart("POST", path, q, body, disableCache, "file")
}
// 通过Base64编码上传图片
func (api *ImageApi) PostImageFrombase64(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/image/frombase64"
	body := make(map[string]any)
	if v, ok := args["imageData"]; ok { body["imageData"] = v }
	if len(body) == 0 {
		return api.c.do("POST", path, q, nil, disableCache)
	}
	return api.c.do("POST", path, q, body, disableCache)
}
// 图片抠图（背景移除）
func (api *ImageApi) PostImageMatting(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/image/matting"
	body := make(map[string]any)
	if v, ok := args["background_color"]; ok { body["background_color"] = v }
	if v, ok := args["feather_px"]; ok { body["feather_px"] = v }
	if v, ok := args["file"]; ok { body["file"] = v }
	if v, ok := args["image_base64"]; ok { body["image_base64"] = v }
	if v, ok := args["image_name"]; ok { body["image_name"] = v }
	if v, ok := args["jpeg_quality"]; ok { body["jpeg_quality"] = v }
	if v, ok := args["model"]; ok { body["model"] = v }
	if v, ok := args["out_format"]; ok { body["out_format"] = v }
	if v, ok := args["output"]; ok { body["output"] = v }
	if v, ok := args["threshold"]; ok { body["threshold"] = v }
	if v, ok := args["url"]; ok { body["url"] = v }
	return api.c.doMultipart("POST", path, q, body, disableCache, "file")
}
// 生成摸摸头GIF
func (api *ImageApi) PostImageMotou(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/image/motou"
	body := make(map[string]any)
	if v, ok := args["bg_color"]; ok { body["bg_color"] = v }
	if v, ok := args["file"]; ok { body["file"] = v }
	if v, ok := args["image_url"]; ok { body["image_url"] = v }
	return api.c.doMultipart("POST", path, q, body, disableCache, "file")
}
// 图片敏感检测
func (api *ImageApi) PostImageNsfw(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/image/nsfw"
	body := make(map[string]any)
	if v, ok := args["file"]; ok { body["file"] = v }
	if v, ok := args["url"]; ok { body["url"] = v }
	return api.c.doMultipart("POST", path, q, body, disableCache, "file")
}
// 通用 OCR 文字识别
func (api *ImageApi) PostImageOcr(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/image/ocr"
	body := make(map[string]any)
	if v, ok := args["enable_cls"]; ok { body["enable_cls"] = v }
	if v, ok := args["file"]; ok { body["file"] = v }
	if v, ok := args["image_base64"]; ok { body["image_base64"] = v }
	if v, ok := args["image_name"]; ok { body["image_name"] = v }
	if v, ok := args["need_location"]; ok { body["need_location"] = v }
	if v, ok := args["return_markdown"]; ok { body["return_markdown"] = v }
	if v, ok := args["url"]; ok { body["url"] = v }
	return api.c.doMultipart("POST", path, q, body, disableCache, "file")
}
// 生成你们怎么不说话了表情包
func (api *ImageApi) PostImageSpeechless(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/image/speechless"
	body := make(map[string]any)
	if v, ok := args["bottom_text"]; ok { body["bottom_text"] = v }
	if v, ok := args["top_text"]; ok { body["top_text"] = v }
	if len(body) == 0 {
		return api.c.do("POST", path, q, nil, disableCache)
	}
	return api.c.do("POST", path, q, body, disableCache)
}
// SVG转图片
func (api *ImageApi) PostImageSvg(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["format"]; ok { q["format"] = fmt.Sprint(v) }
	if v, ok := args["width"]; ok { q["width"] = fmt.Sprint(v) }
	if v, ok := args["height"]; ok { q["height"] = fmt.Sprint(v) }
	if v, ok := args["quality"]; ok { q["quality"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/image/svg"
	body := make(map[string]any)
	if v, ok := args["file"]; ok { body["file"] = v }
	return api.c.doMultipart("POST", path, q, body, disableCache, "file")
}
type MiscApi struct { c *Client }
func (c *Client) Misc() *MiscApi { return &MiscApi{c: c} }
// 程序员历史事件
func (api *MiscApi) GetHistoryProgrammer(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["month"]; ok { q["month"] = fmt.Sprint(v) }
	if v, ok := args["day"]; ok { q["day"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/history/programmer"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 程序员历史上的今天
func (api *MiscApi) GetHistoryProgrammerToday(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/history/programmer/today"
	return api.c.do("GET", path, q, nil, disableCache)
}
// Adcode 国内外行政区域查询
func (api *MiscApi) GetMiscDistrict(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["keywords"]; ok { q["keywords"] = fmt.Sprint(v) }
	if v, ok := args["adcode"]; ok { q["adcode"] = fmt.Sprint(v) }
	if v, ok := args["lat"]; ok { q["lat"] = fmt.Sprint(v) }
	if v, ok := args["lng"]; ok { q["lng"] = fmt.Sprint(v) }
	if v, ok := args["level"]; ok { q["level"] = fmt.Sprint(v) }
	if v, ok := args["country"]; ok { q["country"] = fmt.Sprint(v) }
	if v, ok := args["limit"]; ok { q["limit"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/misc/district"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 查询节假日与万年历
func (api *MiscApi) GetMiscHolidayCalendar(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["date"]; ok { q["date"] = fmt.Sprint(v) }
	if v, ok := args["month"]; ok { q["month"] = fmt.Sprint(v) }
	if v, ok := args["year"]; ok { q["year"] = fmt.Sprint(v) }
	if v, ok := args["timezone"]; ok { q["timezone"] = fmt.Sprint(v) }
	if v, ok := args["holiday_type"]; ok { q["holiday_type"] = fmt.Sprint(v) }
	if v, ok := args["region"]; ok { q["region"] = fmt.Sprint(v) }
	if v, ok := args["include_nearby"]; ok { q["include_nearby"] = fmt.Sprint(v) }
	if v, ok := args["nearby_limit"]; ok { q["nearby_limit"] = fmt.Sprint(v) }
	if v, ok := args["exclude_past"]; ok { q["exclude_past"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/misc/holiday-calendar"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 查询热榜
func (api *MiscApi) GetMiscHotboard(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["type"]; ok { q["type"] = fmt.Sprint(v) }
	if v, ok := args["time"]; ok { q["time"] = fmt.Sprint(v) }
	if v, ok := args["keyword"]; ok { q["keyword"] = fmt.Sprint(v) }
	if v, ok := args["time_start"]; ok { q["time_start"] = fmt.Sprint(v) }
	if v, ok := args["time_end"]; ok { q["time_end"] = fmt.Sprint(v) }
	if v, ok := args["limit"]; ok { q["limit"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/misc/hotboard"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 查询农历时间
func (api *MiscApi) GetMiscLunartime(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["ts"]; ok { q["ts"] = fmt.Sprint(v) }
	if v, ok := args["timezone"]; ok { q["timezone"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/misc/lunartime"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 查询电影票房
func (api *MiscApi) GetMiscMovieBoxOffice(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/misc/movie-box-office"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 电影收视排行查询
func (api *MiscApi) GetMiscMovieRatingRank(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["channel"]; ok { q["channel"] = fmt.Sprint(v) }
	if v, ok := args["platform"]; ok { q["platform"] = fmt.Sprint(v) }
	if v, ok := args["limit"]; ok { q["limit"] = fmt.Sprint(v) }
	if v, ok := args["period"]; ok { q["period"] = fmt.Sprint(v) }
	if v, ok := args["date"]; ok { q["date"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/misc/movie-rating-rank"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 查询手机归属地
func (api *MiscApi) GetMiscPhoneinfo(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["phone"]; ok { q["phone"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/misc/phoneinfo"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 随机数生成
func (api *MiscApi) GetMiscRandomnumber(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["min"]; ok { q["min"] = fmt.Sprint(v) }
	if v, ok := args["max"]; ok { q["max"] = fmt.Sprint(v) }
	if v, ok := args["count"]; ok { q["count"] = fmt.Sprint(v) }
	if v, ok := args["allow_repeat"]; ok { q["allow_repeat"] = fmt.Sprint(v) }
	if v, ok := args["allow_decimal"]; ok { q["allow_decimal"] = fmt.Sprint(v) }
	if v, ok := args["decimal_places"]; ok { q["decimal_places"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/misc/randomnumber"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 转换时间戳 (旧版，推荐使用/convert/unixtime)
func (api *MiscApi) GetMiscTimestamp(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["ts"]; ok { q["ts"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/misc/timestamp"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 获取支持的快递公司列表
func (api *MiscApi) GetMiscTrackingCarriers(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/misc/tracking/carriers"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 识别快递公司
func (api *MiscApi) GetMiscTrackingDetect(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["tracking_number"]; ok { q["tracking_number"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/misc/tracking/detect"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 查询快递物流信息
func (api *MiscApi) GetMiscTrackingQuery(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["tracking_number"]; ok { q["tracking_number"] = fmt.Sprint(v) }
	if v, ok := args["carrier_code"]; ok { q["carrier_code"] = fmt.Sprint(v) }
	if v, ok := args["phone"]; ok { q["phone"] = fmt.Sprint(v) }
	if v, ok := args["refresh"]; ok { q["refresh"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/misc/tracking/query"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 查询天气
func (api *MiscApi) GetMiscWeather(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["city"]; ok { q["city"] = fmt.Sprint(v) }
	if v, ok := args["adcode"]; ok { q["adcode"] = fmt.Sprint(v) }
	if v, ok := args["extended"]; ok { q["extended"] = fmt.Sprint(v) }
	if v, ok := args["forecast"]; ok { q["forecast"] = fmt.Sprint(v) }
	if v, ok := args["hourly"]; ok { q["hourly"] = fmt.Sprint(v) }
	if v, ok := args["minutely"]; ok { q["minutely"] = fmt.Sprint(v) }
	if v, ok := args["indices"]; ok { q["indices"] = fmt.Sprint(v) }
	if v, ok := args["lang"]; ok { q["lang"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/misc/weather"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 查询历史天气
func (api *MiscApi) GetMiscWeatherHistory(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["city"]; ok { q["city"] = fmt.Sprint(v) }
	if v, ok := args["adcode"]; ok { q["adcode"] = fmt.Sprint(v) }
	if v, ok := args["start_date"]; ok { q["start_date"] = fmt.Sprint(v) }
	if v, ok := args["end_date"]; ok { q["end_date"] = fmt.Sprint(v) }
	if v, ok := args["days"]; ok { q["days"] = fmt.Sprint(v) }
	if v, ok := args["lang"]; ok { q["lang"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/misc/weather/history"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 查询世界时间
func (api *MiscApi) GetMiscWorldtime(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["city"]; ok { q["city"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/misc/worldtime"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 计算两个日期之间的时间差值
func (api *MiscApi) PostMiscDateDiff(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/misc/date-diff"
	body := make(map[string]any)
	if v, ok := args["end_date"]; ok { body["end_date"] = v }
	if v, ok := args["format"]; ok { body["format"] = v }
	if v, ok := args["start_date"]; ok { body["start_date"] = v }
	if len(body) == 0 {
		return api.c.do("POST", path, q, nil, disableCache)
	}
	return api.c.do("POST", path, q, body, disableCache)
}
type NetworkApi struct { c *Client }
func (c *Client) Network() *NetworkApi { return &NetworkApi{c: c} }
// 执行DNS解析查询
func (api *NetworkApi) GetNetworkDns(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["domain"]; ok { q["domain"] = fmt.Sprint(v) }
	if v, ok := args["type"]; ok { q["type"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/network/dns"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 查询域名ICP备案信息
func (api *NetworkApi) GetNetworkIcp(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["domain"]; ok { q["domain"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/network/icp"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 查询 IP
func (api *NetworkApi) GetNetworkIpinfo(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["ip"]; ok { q["ip"] = fmt.Sprint(v) }
	if v, ok := args["source"]; ok { q["source"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/network/ipinfo"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 查询我的 IP
func (api *NetworkApi) GetNetworkMyip(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["source"]; ok { q["source"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/network/myip"
	return api.c.do("GET", path, q, nil, disableCache)
}
// Ping 主机
func (api *NetworkApi) GetNetworkPing(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["host"]; ok { q["host"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/network/ping"
	return api.c.do("GET", path, q, nil, disableCache)
}
// Ping 我的 IP
func (api *NetworkApi) GetNetworkPingmyip(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/network/pingmyip"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 端口扫描
func (api *NetworkApi) GetNetworkPortscan(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["host"]; ok { q["host"] = fmt.Sprint(v) }
	if v, ok := args["port"]; ok { q["port"] = fmt.Sprint(v) }
	if v, ok := args["protocol"]; ok { q["protocol"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/network/portscan"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 检查URL的可访问性状态
func (api *NetworkApi) GetNetworkUrlstatus(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["url"]; ok { q["url"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/network/urlstatus"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 查询域名的WHOIS注册信息
func (api *NetworkApi) GetNetworkWhois(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["domain"]; ok { q["domain"] = fmt.Sprint(v) }
	if v, ok := args["format"]; ok { q["format"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/network/whois"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 检查域名在微信中的访问状态
func (api *NetworkApi) GetNetworkWxdomain(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["domain"]; ok { q["domain"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/network/wxdomain"
	return api.c.do("GET", path, q, nil, disableCache)
}
type PoemApi struct { c *Client }
func (c *Client) Poem() *PoemApi { return &PoemApi{c: c} }
// 一言
func (api *PoemApi) GetSaying(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/saying"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 每日一言
func (api *PoemApi) GetSayingDaily(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["source"]; ok { q["source"] = fmt.Sprint(v) }
	if v, ok := args["category"]; ok { q["category"] = fmt.Sprint(v) }
	if v, ok := args["tag"]; ok { q["tag"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/saying/daily"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 一言语料库目录
func (api *PoemApi) GetSayingList(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["source"]; ok { q["source"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/saying/list"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 按当前时段推荐一言
func (api *PoemApi) GetSayingMoment(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["source"]; ok { q["source"] = fmt.Sprint(v) }
	if v, ok := args["category"]; ok { q["category"] = fmt.Sprint(v) }
	if v, ok := args["tag"]; ok { q["tag"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/saying/moment"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 一言（随机/每日/场景/此刻）
func (api *PoemApi) GetSayingRandom(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["mode"]; ok { q["mode"] = fmt.Sprint(v) }
	if v, ok := args["scene"]; ok { q["scene"] = fmt.Sprint(v) }
	if v, ok := args["source"]; ok { q["source"] = fmt.Sprint(v) }
	if v, ok := args["category"]; ok { q["category"] = fmt.Sprint(v) }
	if v, ok := args["tag"]; ok { q["tag"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/saying/random"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 按场景推荐一言
func (api *PoemApi) GetSayingRecommend(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["scene"]; ok { q["scene"] = fmt.Sprint(v) }
	if v, ok := args["source"]; ok { q["source"] = fmt.Sprint(v) }
	if v, ok := args["category"]; ok { q["category"] = fmt.Sprint(v) }
	if v, ok := args["tag"]; ok { q["tag"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/saying/recommend"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 按文本关键词匹配一言
func (api *PoemApi) PostSayingMatch(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/saying/match"
	body := make(map[string]any)
	if v, ok := args["category"]; ok { body["category"] = v }
	if v, ok := args["limit"]; ok { body["limit"] = v }
	if v, ok := args["source"]; ok { body["source"] = v }
	if v, ok := args["tag"]; ok { body["tag"] = v }
	if v, ok := args["text"]; ok { body["text"] = v }
	if len(body) == 0 {
		return api.c.do("POST", path, q, nil, disableCache)
	}
	return api.c.do("POST", path, q, body, disableCache)
}
type RandomApi struct { c *Client }
func (c *Client) Random() *RandomApi { return &RandomApi{c: c} }
// 答案之书
func (api *RandomApi) GetAnswerbookAsk(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["question"]; ok { q["question"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/answerbook/ask"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 随机图片
func (api *RandomApi) GetRandomImage(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["category"]; ok { q["category"] = fmt.Sprint(v) }
	if v, ok := args["type"]; ok { q["type"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/random/image"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 随机字符串
func (api *RandomApi) GetRandomString(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["length"]; ok { q["length"] = fmt.Sprint(v) }
	if v, ok := args["type"]; ok { q["type"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/random/string"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 答案之书 (POST)
func (api *RandomApi) PostAnswerbookAsk(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/answerbook/ask"
	body := make(map[string]any)
	if v, ok := args["question"]; ok { body["question"] = v }
	if len(body) == 0 {
		return api.c.do("POST", path, q, nil, disableCache)
	}
	return api.c.do("POST", path, q, body, disableCache)
}
type SocialApi struct { c *Client }
func (c *Client) Social() *SocialApi { return &SocialApi{c: c} }
// 查询 GitHub 仓库
func (api *SocialApi) GetGithubRepo(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["repo"]; ok { q["repo"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/github/repo"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 查询 GitHub 用户信息
func (api *SocialApi) GetGithubUser(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["user"]; ok { q["user"] = fmt.Sprint(v) }
	if v, ok := args["activity"]; ok { q["activity"] = fmt.Sprint(v) }
	if v, ok := args["activity_scope"]; ok { q["activity_scope"] = fmt.Sprint(v) }
	if v, ok := args["org"]; ok { q["org"] = fmt.Sprint(v) }
	if v, ok := args["pinned"]; ok { q["pinned"] = fmt.Sprint(v) }
	if v, ok := args["repos"]; ok { q["repos"] = fmt.Sprint(v) }
	if v, ok := args["repos_limit"]; ok { q["repos_limit"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/github/user"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 查询 B站投稿
func (api *SocialApi) GetSocialBilibiliArchives(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["mid"]; ok { q["mid"] = fmt.Sprint(v) }
	if v, ok := args["keywords"]; ok { q["keywords"] = fmt.Sprint(v) }
	if v, ok := args["orderby"]; ok { q["orderby"] = fmt.Sprint(v) }
	if v, ok := args["ps"]; ok { q["ps"] = fmt.Sprint(v) }
	if v, ok := args["pn"]; ok { q["pn"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/social/bilibili/archives"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 查询 B站直播间
func (api *SocialApi) GetSocialBilibiliLiveroom(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["mid"]; ok { q["mid"] = fmt.Sprint(v) }
	if v, ok := args["room_id"]; ok { q["room_id"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/social/bilibili/liveroom"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 查询 B站评论
func (api *SocialApi) GetSocialBilibiliReplies(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["oid"]; ok { q["oid"] = fmt.Sprint(v) }
	if v, ok := args["sort"]; ok { q["sort"] = fmt.Sprint(v) }
	if v, ok := args["ps"]; ok { q["ps"] = fmt.Sprint(v) }
	if v, ok := args["pn"]; ok { q["pn"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/social/bilibili/replies"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 查询 B站用户
func (api *SocialApi) GetSocialBilibiliUserinfo(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["uid"]; ok { q["uid"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/social/bilibili/userinfo"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 查询 B站视频
func (api *SocialApi) GetSocialBilibiliVideoinfo(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["aid"]; ok { q["aid"] = fmt.Sprint(v) }
	if v, ok := args["bvid"]; ok { q["bvid"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/social/bilibili/videoinfo"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 查询 QQ 群信息
func (api *SocialApi) GetSocialQqGroupinfo(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["group_id"]; ok { q["group_id"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/social/qq/groupinfo"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 查询 QQ 信息
func (api *SocialApi) GetSocialQqUserinfo(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["qq"]; ok { q["qq"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/social/qq/userinfo"
	return api.c.do("GET", path, q, nil, disableCache)
}
type StatusApi struct { c *Client }
func (c *Client) Status() *StatusApi { return &StatusApi{c: c} }
// 获取应用版本信息
func (api *StatusApi) GetStatusInfo(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/status/info"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 获取公开状态概览
func (api *StatusApi) GetStatusOverview(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["days"]; ok { q["days"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/status/overview"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 限流状态
func (api *StatusApi) GetStatusRatelimit(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/status/ratelimit"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 获取API端点使用统计
func (api *StatusApi) GetStatusUsage(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["path"]; ok { q["path"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/status/usage"
	return api.c.do("GET", path, q, nil, disableCache)
}
type TextApi struct { c *Client }
func (c *Client) Text() *TextApi { return &TextApi{c: c} }
// MD5 哈希
func (api *TextApi) GetTextMd5(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["text"]; ok { q["text"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/text/md5"
	return api.c.do("GET", path, q, nil, disableCache)
}
// AES 解密
func (api *TextApi) PostTextAesDecrypt(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/text/aes/decrypt"
	body := make(map[string]any)
	if v, ok := args["key"]; ok { body["key"] = v }
	if v, ok := args["nonce"]; ok { body["nonce"] = v }
	if v, ok := args["text"]; ok { body["text"] = v }
	if len(body) == 0 {
		return api.c.do("POST", path, q, nil, disableCache)
	}
	return api.c.do("POST", path, q, body, disableCache)
}
// AES高级解密
func (api *TextApi) PostTextAesDecryptAdvanced(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/text/aes/decrypt-advanced"
	body := make(map[string]any)
	if v, ok := args["iv"]; ok { body["iv"] = v }
	if v, ok := args["key"]; ok { body["key"] = v }
	if v, ok := args["mode"]; ok { body["mode"] = v }
	if v, ok := args["padding"]; ok { body["padding"] = v }
	if v, ok := args["text"]; ok { body["text"] = v }
	if len(body) == 0 {
		return api.c.do("POST", path, q, nil, disableCache)
	}
	return api.c.do("POST", path, q, body, disableCache)
}
// AES 加密
func (api *TextApi) PostTextAesEncrypt(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/text/aes/encrypt"
	body := make(map[string]any)
	if v, ok := args["key"]; ok { body["key"] = v }
	if v, ok := args["text"]; ok { body["text"] = v }
	if len(body) == 0 {
		return api.c.do("POST", path, q, nil, disableCache)
	}
	return api.c.do("POST", path, q, body, disableCache)
}
// AES高级加密
func (api *TextApi) PostTextAesEncryptAdvanced(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/text/aes/encrypt-advanced"
	body := make(map[string]any)
	if v, ok := args["iv"]; ok { body["iv"] = v }
	if v, ok := args["key"]; ok { body["key"] = v }
	if v, ok := args["mode"]; ok { body["mode"] = v }
	if v, ok := args["output_format"]; ok { body["output_format"] = v }
	if v, ok := args["padding"]; ok { body["padding"] = v }
	if v, ok := args["text"]; ok { body["text"] = v }
	if len(body) == 0 {
		return api.c.do("POST", path, q, nil, disableCache)
	}
	return api.c.do("POST", path, q, body, disableCache)
}
// 文本分析
func (api *TextApi) PostTextAnalyze(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/text/analyze"
	body := make(map[string]any)
	if v, ok := args["text"]; ok { body["text"] = v }
	if len(body) == 0 {
		return api.c.do("POST", path, q, nil, disableCache)
	}
	return api.c.do("POST", path, q, body, disableCache)
}
// Base64 解码
func (api *TextApi) PostTextBase64Decode(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/text/base64/decode"
	body := make(map[string]any)
	if v, ok := args["text"]; ok { body["text"] = v }
	if len(body) == 0 {
		return api.c.do("POST", path, q, nil, disableCache)
	}
	return api.c.do("POST", path, q, body, disableCache)
}
// Base64 编码
func (api *TextApi) PostTextBase64Encode(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/text/base64/encode"
	body := make(map[string]any)
	if v, ok := args["text"]; ok { body["text"] = v }
	if len(body) == 0 {
		return api.c.do("POST", path, q, nil, disableCache)
	}
	return api.c.do("POST", path, q, body, disableCache)
}
// 格式转换
func (api *TextApi) PostTextConvert(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/text/convert"
	body := make(map[string]any)
	if v, ok := args["from"]; ok { body["from"] = v }
	if v, ok := args["options"]; ok { body["options"] = v }
	if v, ok := args["text"]; ok { body["text"] = v }
	if v, ok := args["to"]; ok { body["to"] = v }
	if len(body) == 0 {
		return api.c.do("POST", path, q, nil, disableCache)
	}
	return api.c.do("POST", path, q, body, disableCache)
}
// Markdown 转 HTML
func (api *TextApi) PostTextMarkdownToHtml(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/text/markdown-to-html"
	body := make(map[string]any)
	if v, ok := args["format"]; ok { body["format"] = v }
	if v, ok := args["sanitize"]; ok { body["sanitize"] = v }
	if v, ok := args["text"]; ok { body["text"] = v }
	if len(body) == 0 {
		return api.c.do("POST", path, q, nil, disableCache)
	}
	return api.c.do("POST", path, q, body, disableCache)
}
// Markdown 转 PDF
func (api *TextApi) PostTextMarkdownToPdf(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/text/markdown-to-pdf"
	body := make(map[string]any)
	if v, ok := args["paper_size"]; ok { body["paper_size"] = v }
	if v, ok := args["text"]; ok { body["text"] = v }
	if v, ok := args["theme"]; ok { body["theme"] = v }
	if len(body) == 0 {
		return api.c.do("POST", path, q, nil, disableCache)
	}
	return api.c.do("POST", path, q, body, disableCache)
}
// MD5 哈希 (POST)
func (api *TextApi) PostTextMd5(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/text/md5"
	body := make(map[string]any)
	if v, ok := args["text"]; ok { body["text"] = v }
	if len(body) == 0 {
		return api.c.do("POST", path, q, nil, disableCache)
	}
	return api.c.do("POST", path, q, body, disableCache)
}
// MD5 校验
func (api *TextApi) PostTextMd5Verify(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/text/md5/verify"
	body := make(map[string]any)
	if v, ok := args["hash"]; ok { body["hash"] = v }
	if v, ok := args["text"]; ok { body["text"] = v }
	if len(body) == 0 {
		return api.c.do("POST", path, q, nil, disableCache)
	}
	return api.c.do("POST", path, q, body, disableCache)
}
type TranslateApi struct { c *Client }
func (c *Client) Translate() *TranslateApi { return &TranslateApi{c: c} }
// AI翻译配置
func (api *TranslateApi) GetAiTranslateLanguages(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/ai/translate/languages"
	return api.c.do("GET", path, q, nil, disableCache)
}
// AI智能翻译
func (api *TranslateApi) PostAiTranslate(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["target_lang"]; ok { q["target_lang"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/ai/translate"
	body := make(map[string]any)
	if v, ok := args["context"]; ok { body["context"] = v }
	if v, ok := args["preserve_format"]; ok { body["preserve_format"] = v }
	if v, ok := args["source_lang"]; ok { body["source_lang"] = v }
	if v, ok := args["style"]; ok { body["style"] = v }
	if v, ok := args["text"]; ok { body["text"] = v }
	if len(body) == 0 {
		return api.c.do("POST", path, q, nil, disableCache)
	}
	return api.c.do("POST", path, q, body, disableCache)
}
// 流式翻译（中英互译）
func (api *TranslateApi) PostTranslateStream(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/translate/stream"
	body := make(map[string]any)
	if v, ok := args["from_lang"]; ok { body["from_lang"] = v }
	if v, ok := args["query"]; ok { body["query"] = v }
	if v, ok := args["to_lang"]; ok { body["to_lang"] = v }
	if v, ok := args["tone"]; ok { body["tone"] = v }
	if len(body) == 0 {
		return api.c.do("POST", path, q, nil, disableCache)
	}
	return api.c.do("POST", path, q, body, disableCache)
}
// 翻译
func (api *TranslateApi) PostTranslateText(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["to_lang"]; ok { q["to_lang"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/translate/text"
	body := make(map[string]any)
	if v, ok := args["text"]; ok { body["text"] = v }
	if len(body) == 0 {
		return api.c.do("POST", path, q, nil, disableCache)
	}
	return api.c.do("POST", path, q, body, disableCache)
}
type WebparseApi struct { c *Client }
func (c *Client) Webparse() *WebparseApi { return &WebparseApi{c: c} }
// 转换任务状态
func (api *WebparseApi) GetWebTomarkdownAsyncStatus(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/web/tomarkdown/async/{task_id}"
	if v, ok := args["task_id"]; ok { path = strings.ReplaceAll(path, "{"+"task_id"+"}", fmt.Sprint(v)) }
	return api.c.do("GET", path, q, nil, disableCache)
}
// 提取网页图片
func (api *WebparseApi) GetWebparseExtractimages(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["url"]; ok { q["url"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/webparse/extractimages"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 提取网页元数据
func (api *WebparseApi) GetWebparseMetadata(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["url"]; ok { q["url"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/webparse/metadata"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 网页转 Markdown
func (api *WebparseApi) PostWebTomarkdownAsync(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["url"]; ok { q["url"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/web/tomarkdown/async"
	return api.c.do("POST", path, q, nil, disableCache)
}
type DaiMaZhiXingApi struct { c *Client }
func (c *Client) DaiMaZhiXing() *DaiMaZhiXingApi { return &DaiMaZhiXingApi{c: c} }
// 在线运行代码
func (api *DaiMaZhiXingApi) PostExecutionRun(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/execution/run"
	body := make(map[string]any)
	if v, ok := args["code"]; ok { body["code"] = v }
	if v, ok := args["language"]; ok { body["language"] = v }
	if v, ok := args["network"]; ok { body["network"] = v }
	if v, ok := args["packs"]; ok { body["packs"] = v }
	if v, ok := args["stdin"]; ok { body["stdin"] = v }
	if v, ok := args["timeout_ms"]; ok { body["timeout_ms"] = v }
	if len(body) == 0 {
		return api.c.do("POST", path, q, nil, disableCache)
	}
	return api.c.do("POST", path, q, body, disableCache)
}
type MinGanCiShiBieApi struct { c *Client }
func (c *Client) MinGanCiShiBie() *MinGanCiShiBieApi { return &MinGanCiShiBieApi{c: c} }
// 敏感词分析 (GET)
func (api *MinGanCiShiBieApi) GetSensitiveWordAnalyzeQuery(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["keyword"]; ok { q["keyword"] = fmt.Sprint(v) }
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/sensitive-word/analyze-query"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 分析敏感词
func (api *MinGanCiShiBieApi) PostSensitiveWordAnalyze(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/sensitive-word/analyze"
	body := make(map[string]any)
	if v, ok := args["keyword"]; ok { body["keyword"] = v }
	if v, ok := args["keywords"]; ok { body["keywords"] = v }
	if len(body) == 0 {
		return api.c.do("POST", path, q, nil, disableCache)
	}
	return api.c.do("POST", path, q, body, disableCache)
}
// 敏感词检测（快速）
func (api *MinGanCiShiBieApi) PostSensitiveWordQuickCheck(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/text/profanitycheck"
	body := make(map[string]any)
	if v, ok := args["text"]; ok { body["text"] = v }
	if len(body) == 0 {
		return api.c.do("POST", path, q, nil, disableCache)
	}
	return api.c.do("POST", path, q, body, disableCache)
}
type ZhiNengSouSuoApi struct { c *Client }
func (c *Client) ZhiNengSouSuo() *ZhiNengSouSuoApi { return &ZhiNengSouSuoApi{c: c} }
// 搜索引擎配置
func (api *ZhiNengSouSuoApi) GetSearchEngines(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/search/engines"
	return api.c.do("GET", path, q, nil, disableCache)
}
// 智能搜索
func (api *ZhiNengSouSuoApi) PostSearchAggregate(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/search/aggregate"
	body := make(map[string]any)
	if v, ok := args["fetch_full"]; ok { body["fetch_full"] = v }
	if v, ok := args["filetype"]; ok { body["filetype"] = v }
	if v, ok := args["query"]; ok { body["query"] = v }
	if v, ok := args["site"]; ok { body["site"] = v }
	if v, ok := args["sort"]; ok { body["sort"] = v }
	if v, ok := args["time_range"]; ok { body["time_range"] = v }
	if len(body) == 0 {
		return api.c.do("POST", path, q, nil, disableCache)
	}
	return api.c.do("POST", path, q, body, disableCache)
}
type ShuiYinYuAigcBiaoShiApi struct { c *Client }
func (c *Client) ShuiYinYuAigcBiaoShi() *ShuiYinYuAigcBiaoShiApi { return &ShuiYinYuAigcBiaoShiApi{c: c} }
// 提取图片隐水印
func (api *ShuiYinYuAigcBiaoShiApi) PostWatermarkDecode(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/watermark/decode"
	body := make(map[string]any)
	if v, ok := args["ecc"]; ok { body["ecc"] = v }
	if v, ok := args["file"]; ok { body["file"] = v }
	if v, ok := args["image_base64"]; ok { body["image_base64"] = v }
	if v, ok := args["model_type"]; ok { body["model_type"] = v }
	if v, ok := args["url"]; ok { body["url"] = v }
	return api.c.doMultipart("POST", path, q, body, disableCache, "file")
}
// 添加图片隐水印
func (api *ShuiYinYuAigcBiaoShiApi) PostWatermarkEmbed(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/watermark/embed"
	body := make(map[string]any)
	if v, ok := args["ecc"]; ok { body["ecc"] = v }
	if v, ok := args["file"]; ok { body["file"] = v }
	if v, ok := args["image_base64"]; ok { body["image_base64"] = v }
	if v, ok := args["jpeg_quality"]; ok { body["jpeg_quality"] = v }
	if v, ok := args["model_type"]; ok { body["model_type"] = v }
	if v, ok := args["out_format"]; ok { body["out_format"] = v }
	if v, ok := args["payload"]; ok { body["payload"] = v }
	if v, ok := args["strength"]; ok { body["strength"] = v }
	if v, ok := args["url"]; ok { body["url"] = v }
	return api.c.doMultipart("POST", path, q, body, disableCache, "file")
}
// 添加 AI 生成内容标识
func (api *ShuiYinYuAigcBiaoShiApi) PostWatermarkLabel(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/watermark/label"
	body := make(map[string]any)
	if v, ok := args["content_producer"]; ok { body["content_producer"] = v }
	if v, ok := args["content_propagator"]; ok { body["content_propagator"] = v }
	if v, ok := args["embed_watermark"]; ok { body["embed_watermark"] = v }
	if v, ok := args["explicit_height_ratio"]; ok { body["explicit_height_ratio"] = v }
	if v, ok := args["explicit_label"]; ok { body["explicit_label"] = v }
	if v, ok := args["explicit_position"]; ok { body["explicit_position"] = v }
	if v, ok := args["explicit_text"]; ok { body["explicit_text"] = v }
	if v, ok := args["file"]; ok { body["file"] = v }
	if v, ok := args["image_base64"]; ok { body["image_base64"] = v }
	if v, ok := args["jpeg_quality"]; ok { body["jpeg_quality"] = v }
	if v, ok := args["label"]; ok { body["label"] = v }
	if v, ok := args["out_format"]; ok { body["out_format"] = v }
	if v, ok := args["produce_id"]; ok { body["produce_id"] = v }
	if v, ok := args["propagate_id"]; ok { body["propagate_id"] = v }
	if v, ok := args["skip_metadata"]; ok { body["skip_metadata"] = v }
	if v, ok := args["url"]; ok { body["url"] = v }
	if v, ok := args["watermark_payload"]; ok { body["watermark_payload"] = v }
	return api.c.doMultipart("POST", path, q, body, disableCache, "file")
}
// 生成 AIGC 服务提供者编码
func (api *ShuiYinYuAigcBiaoShiApi) PostWatermarkProducerCode(args map[string]any) (any, error) {
	q := map[string]string{}
	var disableCache *bool
	if v, ok := args["_t"]; ok { q["_t"] = fmt.Sprint(v) }
	if v, ok := args["disableCache"]; ok {
		if parsed, parsedOK := parseOptionalBool(v); parsedOK {
			disableCache = &parsed
		}
	}
	if disableCache == nil {
		if v, ok := args["disable_cache"]; ok {
			if parsed, parsedOK := parseOptionalBool(v); parsedOK {
				disableCache = &parsed
			}
		}
	}
	path := "/api/v1/watermark/producer-code"
	body := make(map[string]any)
	if v, ok := args["binding"]; ok { body["binding"] = v }
	if v, ok := args["code"]; ok { body["code"] = v }
	if v, ok := args["identifier"]; ok { body["identifier"] = v }
	if v, ok := args["model_code"]; ok { body["model_code"] = v }
	if v, ok := args["service_type"]; ok { body["service_type"] = v }
	if v, ok := args["subject_type"]; ok { body["subject_type"] = v }
	if len(body) == 0 {
		return api.c.do("POST", path, q, nil, disableCache)
	}
	return api.c.do("POST", path, q, body, disableCache)
}
