# \FoodAPI

All URIs are relative to *https://uapis.cn*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetFoodIngredient**](FoodAPI.md#GetFoodIngredient) | **Get** /food/ingredient | 食材搜索
[**GetFoodIngredientDetail**](FoodAPI.md#GetFoodIngredientDetail) | **Get** /food/ingredient/detail | 食材营养详情
[**GetFoodRecipe**](FoodAPI.md#GetFoodRecipe) | **Get** /food/recipe | 菜谱搜索
[**GetFoodRecipeDetail**](FoodAPI.md#GetFoodRecipeDetail) | **Get** /food/recipe/detail | 菜谱详情



## GetFoodIngredient

> GetFoodIngredient200Response GetFoodIngredient(ctx).Keyword(keyword).Page(page).Execute()

食材搜索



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
	keyword := "白菜" // string | 食材关键词，长度不超过 64 个字符。
	page := int32(56) // int32 | 分页页码。范围 1-100。 (optional) (default to 1)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FoodAPI.GetFoodIngredient(context.Background()).Keyword(keyword).Page(page).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FoodAPI.GetFoodIngredient``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetFoodIngredient`: GetFoodIngredient200Response
	fmt.Fprintf(os.Stdout, "Response from `FoodAPI.GetFoodIngredient`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetFoodIngredientRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **keyword** | **string** | 食材关键词，长度不超过 64 个字符。 | 
 **page** | **int32** | 分页页码。范围 1-100。 | [default to 1]

### Return type

[**GetFoodIngredient200Response**](GetFoodIngredient200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetFoodIngredientDetail

> GetFoodIngredientDetail200Response GetFoodIngredientDetail(ctx).Name(name).Code(code).Execute()

食材营养详情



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
	name := "小白菜" // string | 食材名称，如：小白菜。与 code 参数二选一。 (optional)
	code := "code_example" // string | 食材独有编码。与 name 参数二选一。 (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FoodAPI.GetFoodIngredientDetail(context.Background()).Name(name).Code(code).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FoodAPI.GetFoodIngredientDetail``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetFoodIngredientDetail`: GetFoodIngredientDetail200Response
	fmt.Fprintf(os.Stdout, "Response from `FoodAPI.GetFoodIngredientDetail`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetFoodIngredientDetailRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **name** | **string** | 食材名称，如：小白菜。与 code 参数二选一。 | 
 **code** | **string** | 食材独有编码。与 name 参数二选一。 | 

### Return type

[**GetFoodIngredientDetail200Response**](GetFoodIngredientDetail200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetFoodRecipe

> GetFoodRecipe200Response GetFoodRecipe(ctx).Keyword(keyword).Execute()

菜谱搜索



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
	keyword := "番茄炒蛋" // string | 菜名或食材关键词，长度不超过 64 个字符。

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FoodAPI.GetFoodRecipe(context.Background()).Keyword(keyword).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FoodAPI.GetFoodRecipe``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetFoodRecipe`: GetFoodRecipe200Response
	fmt.Fprintf(os.Stdout, "Response from `FoodAPI.GetFoodRecipe`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetFoodRecipeRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **keyword** | **string** | 菜名或食材关键词，长度不超过 64 个字符。 | 

### Return type

[**GetFoodRecipe200Response**](GetFoodRecipe200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetFoodRecipeDetail

> GetFoodRecipeDetail200Response GetFoodRecipeDetail(ctx).Id(id).Execute()

菜谱详情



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
	id := "xcf:104493058" // string | 菜谱的唯一标识 ID。

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FoodAPI.GetFoodRecipeDetail(context.Background()).Id(id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FoodAPI.GetFoodRecipeDetail``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetFoodRecipeDetail`: GetFoodRecipeDetail200Response
	fmt.Fprintf(os.Stdout, "Response from `FoodAPI.GetFoodRecipeDetail`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetFoodRecipeDetailRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **string** | 菜谱的唯一标识 ID。 | 

### Return type

[**GetFoodRecipeDetail200Response**](GetFoodRecipeDetail200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

