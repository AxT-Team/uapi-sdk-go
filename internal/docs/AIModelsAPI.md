# \AIModelsAPI

All URIs are relative to *https://uapis.cn*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetAiModels**](AIModelsAPI.md#GetAiModels) | **Get** /ai/models | 查询 AI 模型列表



## GetAiModels

> GetAiModels200Response GetAiModels(ctx).Q(q).Provider(provider).Type_(type_).Modality(modality).Capability(capability).Sort(sort).Order(order).Page(page).Limit(limit).Execute()

查询 AI 模型列表



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	q := "q_example" // string | 全局模糊搜索关键词，支持匹配模型 ID、名称、厂商或模型描述。 (optional)
	provider := "deepseek" // string | 按模型所属厂商过滤。支持逗号分隔多选，例如 `deepseek,openai`。查看[全部支持厂商](#enum-list)。 (optional)
	type_ := "type__example" // string | 按模型的基础用途类型过滤。 (optional)
	modality := "modality_example" // string | 按模型支持的模态过滤。只要模型的输入或输出支持该模态即算命中。 (optional)
	capability := "capability_example" // string | 按模型支持的进阶功能能力过滤。 (optional)
	sort := "sort_example" // string | 排序字段。不传则使用系统默认排序。 (optional)
	order := "order_example" // string | 排序方向。 (optional)
	page := int32(56) // int32 | 当前请求的页码。默认为 1。 (optional) (default to 1)
	limit := int32(100) // int32 | 单次返回的最大数量。范围 0 - 5000。默认值为 0，表示不做分页限制，直接返回全部。 (optional) (default to 0)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AIModelsAPI.GetAiModels(context.Background()).Q(q).Provider(provider).Type_(type_).Modality(modality).Capability(capability).Sort(sort).Order(order).Page(page).Limit(limit).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AIModelsAPI.GetAiModels``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAiModels`: GetAiModels200Response
	fmt.Fprintf(os.Stdout, "Response from `AIModelsAPI.GetAiModels`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetAiModelsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **q** | **string** | 全局模糊搜索关键词，支持匹配模型 ID、名称、厂商或模型描述。 | 
 **provider** | **string** | 按模型所属厂商过滤。支持逗号分隔多选，例如 &#x60;deepseek,openai&#x60;。查看[全部支持厂商](#enum-list)。 | 
 **type_** | **string** | 按模型的基础用途类型过滤。 | 
 **modality** | **string** | 按模型支持的模态过滤。只要模型的输入或输出支持该模态即算命中。 | 
 **capability** | **string** | 按模型支持的进阶功能能力过滤。 | 
 **sort** | **string** | 排序字段。不传则使用系统默认排序。 | 
 **order** | **string** | 排序方向。 | 
 **page** | **int32** | 当前请求的页码。默认为 1。 | [default to 1]
 **limit** | **int32** | 单次返回的最大数量。范围 0 - 5000。默认值为 0，表示不做分页限制，直接返回全部。 | [default to 0]

### Return type

[**GetAiModels200Response**](GetAiModels200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

