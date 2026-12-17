# PostSensitiveWordQuickCheckRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Text** | **string** | 需要检测的文本内容。支持简体和繁体中文。单次请求文本上限为 256KB（按 UTF-8 编码字节数计，纯中文约 8.7 万字），超出将返回 413 错误。 | 

## Methods

### NewPostSensitiveWordQuickCheckRequest

`func NewPostSensitiveWordQuickCheckRequest(text string, ) *PostSensitiveWordQuickCheckRequest`

NewPostSensitiveWordQuickCheckRequest instantiates a new PostSensitiveWordQuickCheckRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPostSensitiveWordQuickCheckRequestWithDefaults

`func NewPostSensitiveWordQuickCheckRequestWithDefaults() *PostSensitiveWordQuickCheckRequest`

NewPostSensitiveWordQuickCheckRequestWithDefaults instantiates a new PostSensitiveWordQuickCheckRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetText

`func (o *PostSensitiveWordQuickCheckRequest) GetText() string`

GetText returns the Text field if non-nil, zero value otherwise.

### GetTextOk

`func (o *PostSensitiveWordQuickCheckRequest) GetTextOk() (*string, bool)`

GetTextOk returns a tuple with the Text field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetText

`func (o *PostSensitiveWordQuickCheckRequest) SetText(v string)`

SetText sets Text field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


