# PostSensitiveWordAnalyzeRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Keyword** | Pointer to **string** | 要分析的单个关键词。最长 1,000 字符。 | [optional] 
**Keywords** | Pointer to **[]string** | 待分析的关键词列表（兼容批量模式，单条最多 1000 字符，整次请求合计最多 20000 字符；若同时传入 keyword 则优先使用 keyword）。 | [optional] 

## Methods

### NewPostSensitiveWordAnalyzeRequest

`func NewPostSensitiveWordAnalyzeRequest() *PostSensitiveWordAnalyzeRequest`

NewPostSensitiveWordAnalyzeRequest instantiates a new PostSensitiveWordAnalyzeRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPostSensitiveWordAnalyzeRequestWithDefaults

`func NewPostSensitiveWordAnalyzeRequestWithDefaults() *PostSensitiveWordAnalyzeRequest`

NewPostSensitiveWordAnalyzeRequestWithDefaults instantiates a new PostSensitiveWordAnalyzeRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetKeyword

`func (o *PostSensitiveWordAnalyzeRequest) GetKeyword() string`

GetKeyword returns the Keyword field if non-nil, zero value otherwise.

### GetKeywordOk

`func (o *PostSensitiveWordAnalyzeRequest) GetKeywordOk() (*string, bool)`

GetKeywordOk returns a tuple with the Keyword field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeyword

`func (o *PostSensitiveWordAnalyzeRequest) SetKeyword(v string)`

SetKeyword sets Keyword field to given value.

### HasKeyword

`func (o *PostSensitiveWordAnalyzeRequest) HasKeyword() bool`

HasKeyword returns a boolean if a field has been set.

### GetKeywords

`func (o *PostSensitiveWordAnalyzeRequest) GetKeywords() []string`

GetKeywords returns the Keywords field if non-nil, zero value otherwise.

### GetKeywordsOk

`func (o *PostSensitiveWordAnalyzeRequest) GetKeywordsOk() (*[]string, bool)`

GetKeywordsOk returns a tuple with the Keywords field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeywords

`func (o *PostSensitiveWordAnalyzeRequest) SetKeywords(v []string)`

SetKeywords sets Keywords field to given value.

### HasKeywords

`func (o *PostSensitiveWordAnalyzeRequest) HasKeywords() bool`

HasKeywords returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


