# \PoemAPI

All URIs are relative to *https://uapis.cn*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetSaying**](PoemAPI.md#GetSaying) | **Get** /saying | 一言
[**GetSayingDaily**](PoemAPI.md#GetSayingDaily) | **Get** /saying/daily | 每日一言
[**GetSayingList**](PoemAPI.md#GetSayingList) | **Get** /saying/list | 一言语料库目录
[**GetSayingMoment**](PoemAPI.md#GetSayingMoment) | **Get** /saying/moment | 按当前时段推荐一言
[**GetSayingRandom**](PoemAPI.md#GetSayingRandom) | **Get** /saying/random | 一言（随机/每日/场景/此刻）
[**GetSayingRecommend**](PoemAPI.md#GetSayingRecommend) | **Get** /saying/recommend | 按场景推荐一言
[**PostSayingMatch**](PoemAPI.md#PostSayingMatch) | **Post** /saying/match | 按文本关键词匹配一言



## GetSaying

> GetSaying200Response GetSaying(ctx).Execute()

一言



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PoemAPI.GetSaying(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PoemAPI.GetSaying``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSaying`: GetSaying200Response
	fmt.Fprintf(os.Stdout, "Response from `PoemAPI.GetSaying`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiGetSayingRequest struct via the builder pattern


### Return type

[**GetSaying200Response**](GetSaying200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSayingDaily

> GetSayingDaily200Response GetSayingDaily(ctx).Source(source).Category(category).Tag(tag).Execute()

每日一言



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
	source := "source_example" // string | 语料库来源过滤，支持逗号分隔多个值。 (optional)
	category := "category_example" // string | 语料分类过滤，支持逗号分隔多个值。 (optional)
	tag := "tag_example" // string | 语料标签过滤，支持逗号分隔多个值。 (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PoemAPI.GetSayingDaily(context.Background()).Source(source).Category(category).Tag(tag).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PoemAPI.GetSayingDaily``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSayingDaily`: GetSayingDaily200Response
	fmt.Fprintf(os.Stdout, "Response from `PoemAPI.GetSayingDaily`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetSayingDailyRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **source** | **string** | 语料库来源过滤，支持逗号分隔多个值。 | 
 **category** | **string** | 语料分类过滤，支持逗号分隔多个值。 | 
 **tag** | **string** | 语料标签过滤，支持逗号分隔多个值。 | 

### Return type

[**GetSayingDaily200Response**](GetSayingDaily200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSayingList

> GetSayingList200Response GetSayingList(ctx).Source(source).Execute()

一言语料库目录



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
	source := "source_example" // string | 按语料库来源过滤，支持逗号分隔多个值。 (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PoemAPI.GetSayingList(context.Background()).Source(source).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PoemAPI.GetSayingList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSayingList`: GetSayingList200Response
	fmt.Fprintf(os.Stdout, "Response from `PoemAPI.GetSayingList`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetSayingListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **source** | **string** | 按语料库来源过滤，支持逗号分隔多个值。 | 

### Return type

[**GetSayingList200Response**](GetSayingList200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSayingMoment

> GetSayingMoment200Response GetSayingMoment(ctx).Source(source).Category(category).Tag(tag).Execute()

按当前时段推荐一言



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
	source := "source_example" // string | 语料库来源过滤，支持逗号分隔多个值。 (optional)
	category := "category_example" // string | 语料分类过滤，支持逗号分隔多个值。 (optional)
	tag := "tag_example" // string | 语料标签过滤，支持逗号分隔多个值。 (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PoemAPI.GetSayingMoment(context.Background()).Source(source).Category(category).Tag(tag).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PoemAPI.GetSayingMoment``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSayingMoment`: GetSayingMoment200Response
	fmt.Fprintf(os.Stdout, "Response from `PoemAPI.GetSayingMoment`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetSayingMomentRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **source** | **string** | 语料库来源过滤，支持逗号分隔多个值。 | 
 **category** | **string** | 语料分类过滤，支持逗号分隔多个值。 | 
 **tag** | **string** | 语料标签过滤，支持逗号分隔多个值。 | 

### Return type

[**GetSayingMoment200Response**](GetSayingMoment200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSayingRandom

> GetSayingRandom200Response GetSayingRandom(ctx).Mode(mode).Scene(scene).Source(source).Category(category).Tag(tag).Execute()

一言（随机/每日/场景/此刻）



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
	mode := "mode_example" // string | 运行模式。不传或 random 为随机一言；可选 daily、recommend、moment。 (optional) (default to "random")
	scene := "scene_example" // string | 推荐场景。当 mode=recommend 时必填，例如 night、morning、work 等。请从[支持的场景列表](#enum-list)中选择。 (optional)
	source := "source_example" // string | 语料来源过滤。支持重复传参，或使用逗号/分号分隔多个值。请从[支持的来源列表](#enum-list)中选择。 (optional)
	category := "category_example" // string | 分类过滤。支持重复传参，或使用逗号/分号分隔多个值。请从[支持的分类列表](#enum-list)中选择。 (optional)
	tag := "tag_example" // string | 标签过滤。支持重复传参，或使用逗号/分号分隔多个值。请从[支持的标签列表](#enum-list)中选择。 (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PoemAPI.GetSayingRandom(context.Background()).Mode(mode).Scene(scene).Source(source).Category(category).Tag(tag).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PoemAPI.GetSayingRandom``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSayingRandom`: GetSayingRandom200Response
	fmt.Fprintf(os.Stdout, "Response from `PoemAPI.GetSayingRandom`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetSayingRandomRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **mode** | **string** | 运行模式。不传或 random 为随机一言；可选 daily、recommend、moment。 | [default to &quot;random&quot;]
 **scene** | **string** | 推荐场景。当 mode&#x3D;recommend 时必填，例如 night、morning、work 等。请从[支持的场景列表](#enum-list)中选择。 | 
 **source** | **string** | 语料来源过滤。支持重复传参，或使用逗号/分号分隔多个值。请从[支持的来源列表](#enum-list)中选择。 | 
 **category** | **string** | 分类过滤。支持重复传参，或使用逗号/分号分隔多个值。请从[支持的分类列表](#enum-list)中选择。 | 
 **tag** | **string** | 标签过滤。支持重复传参，或使用逗号/分号分隔多个值。请从[支持的标签列表](#enum-list)中选择。 | 

### Return type

[**GetSayingRandom200Response**](GetSayingRandom200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSayingRecommend

> GetSayingRecommend200Response GetSayingRecommend(ctx).Scene(scene).Source(source).Category(category).Tag(tag).Execute()

按场景推荐一言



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
	scene := "scene_example" // string | 推荐场景标识。 (optional)
	source := "source_example" // string | 语料库来源过滤，支持逗号分隔多个值。 (optional)
	category := "category_example" // string | 语料分类过滤，支持逗号分隔多个值。 (optional)
	tag := "tag_example" // string | 语料标签过滤，支持逗号分隔多个值。 (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PoemAPI.GetSayingRecommend(context.Background()).Scene(scene).Source(source).Category(category).Tag(tag).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PoemAPI.GetSayingRecommend``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSayingRecommend`: GetSayingRecommend200Response
	fmt.Fprintf(os.Stdout, "Response from `PoemAPI.GetSayingRecommend`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetSayingRecommendRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **scene** | **string** | 推荐场景标识。 | 
 **source** | **string** | 语料库来源过滤，支持逗号分隔多个值。 | 
 **category** | **string** | 语料分类过滤，支持逗号分隔多个值。 | 
 **tag** | **string** | 语料标签过滤，支持逗号分隔多个值。 | 

### Return type

[**GetSayingRecommend200Response**](GetSayingRecommend200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PostSayingMatch

> PostSayingMatch200Response PostSayingMatch(ctx).PostSayingMatchRequest(postSayingMatchRequest).Execute()

按文本关键词匹配一言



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
	postSayingMatchRequest := *openapiclient.NewPostSayingMatchRequest("Text_example") // PostSayingMatchRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PoemAPI.PostSayingMatch(context.Background()).PostSayingMatchRequest(postSayingMatchRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PoemAPI.PostSayingMatch``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PostSayingMatch`: PostSayingMatch200Response
	fmt.Fprintf(os.Stdout, "Response from `PoemAPI.PostSayingMatch`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiPostSayingMatchRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **postSayingMatchRequest** | [**PostSayingMatchRequest**](PostSayingMatchRequest.md) |  | 

### Return type

[**PostSayingMatch200Response**](PostSayingMatch200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

