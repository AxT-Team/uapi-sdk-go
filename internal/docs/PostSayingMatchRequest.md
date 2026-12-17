# PostSayingMatchRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Category** | Pointer to **string** | 分类过滤（逗号分隔） | [optional] 
**Limit** | Pointer to **int32** | 返回条数上限 | [optional] 
**Source** | Pointer to **string** | 语料库过滤（逗号分隔） | [optional] 
**Tag** | Pointer to **string** | 标签过滤（逗号分隔） | [optional] 
**Text** | **string** | 待匹配的输入文本 | 

## Methods

### NewPostSayingMatchRequest

`func NewPostSayingMatchRequest(text string, ) *PostSayingMatchRequest`

NewPostSayingMatchRequest instantiates a new PostSayingMatchRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPostSayingMatchRequestWithDefaults

`func NewPostSayingMatchRequestWithDefaults() *PostSayingMatchRequest`

NewPostSayingMatchRequestWithDefaults instantiates a new PostSayingMatchRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCategory

`func (o *PostSayingMatchRequest) GetCategory() string`

GetCategory returns the Category field if non-nil, zero value otherwise.

### GetCategoryOk

`func (o *PostSayingMatchRequest) GetCategoryOk() (*string, bool)`

GetCategoryOk returns a tuple with the Category field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCategory

`func (o *PostSayingMatchRequest) SetCategory(v string)`

SetCategory sets Category field to given value.

### HasCategory

`func (o *PostSayingMatchRequest) HasCategory() bool`

HasCategory returns a boolean if a field has been set.

### GetLimit

`func (o *PostSayingMatchRequest) GetLimit() int32`

GetLimit returns the Limit field if non-nil, zero value otherwise.

### GetLimitOk

`func (o *PostSayingMatchRequest) GetLimitOk() (*int32, bool)`

GetLimitOk returns a tuple with the Limit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimit

`func (o *PostSayingMatchRequest) SetLimit(v int32)`

SetLimit sets Limit field to given value.

### HasLimit

`func (o *PostSayingMatchRequest) HasLimit() bool`

HasLimit returns a boolean if a field has been set.

### GetSource

`func (o *PostSayingMatchRequest) GetSource() string`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *PostSayingMatchRequest) GetSourceOk() (*string, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *PostSayingMatchRequest) SetSource(v string)`

SetSource sets Source field to given value.

### HasSource

`func (o *PostSayingMatchRequest) HasSource() bool`

HasSource returns a boolean if a field has been set.

### GetTag

`func (o *PostSayingMatchRequest) GetTag() string`

GetTag returns the Tag field if non-nil, zero value otherwise.

### GetTagOk

`func (o *PostSayingMatchRequest) GetTagOk() (*string, bool)`

GetTagOk returns a tuple with the Tag field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTag

`func (o *PostSayingMatchRequest) SetTag(v string)`

SetTag sets Tag field to given value.

### HasTag

`func (o *PostSayingMatchRequest) HasTag() bool`

HasTag returns a boolean if a field has been set.

### GetText

`func (o *PostSayingMatchRequest) GetText() string`

GetText returns the Text field if non-nil, zero value otherwise.

### GetTextOk

`func (o *PostSayingMatchRequest) GetTextOk() (*string, bool)`

GetTextOk returns a tuple with the Text field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetText

`func (o *PostSayingMatchRequest) SetText(v string)`

SetText sets Text field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


