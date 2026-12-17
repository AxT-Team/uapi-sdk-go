# PostAiTranslate422Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Error** | Pointer to **string** |  | [optional] 
**IsBatch** | Pointer to **bool** | 是否为批量翻译请求。 | [optional] 
**Message** | Pointer to **string** |  | [optional] 

## Methods

### NewPostAiTranslate422Response

`func NewPostAiTranslate422Response() *PostAiTranslate422Response`

NewPostAiTranslate422Response instantiates a new PostAiTranslate422Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPostAiTranslate422ResponseWithDefaults

`func NewPostAiTranslate422ResponseWithDefaults() *PostAiTranslate422Response`

NewPostAiTranslate422ResponseWithDefaults instantiates a new PostAiTranslate422Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetError

`func (o *PostAiTranslate422Response) GetError() string`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *PostAiTranslate422Response) GetErrorOk() (*string, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *PostAiTranslate422Response) SetError(v string)`

SetError sets Error field to given value.

### HasError

`func (o *PostAiTranslate422Response) HasError() bool`

HasError returns a boolean if a field has been set.

### GetIsBatch

`func (o *PostAiTranslate422Response) GetIsBatch() bool`

GetIsBatch returns the IsBatch field if non-nil, zero value otherwise.

### GetIsBatchOk

`func (o *PostAiTranslate422Response) GetIsBatchOk() (*bool, bool)`

GetIsBatchOk returns a tuple with the IsBatch field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsBatch

`func (o *PostAiTranslate422Response) SetIsBatch(v bool)`

SetIsBatch sets IsBatch field to given value.

### HasIsBatch

`func (o *PostAiTranslate422Response) HasIsBatch() bool`

HasIsBatch returns a boolean if a field has been set.

### GetMessage

`func (o *PostAiTranslate422Response) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *PostAiTranslate422Response) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *PostAiTranslate422Response) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *PostAiTranslate422Response) HasMessage() bool`

HasMessage returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


