# GetAiModels200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]GetAiModels200ResponseDataInner**](GetAiModels200ResponseDataInner.md) | 模型数据列表。 | [optional] 
**Meta** | Pointer to [**GetAiModels200ResponseMeta**](GetAiModels200ResponseMeta.md) |  | [optional] 

## Methods

### NewGetAiModels200Response

`func NewGetAiModels200Response() *GetAiModels200Response`

NewGetAiModels200Response instantiates a new GetAiModels200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetAiModels200ResponseWithDefaults

`func NewGetAiModels200ResponseWithDefaults() *GetAiModels200Response`

NewGetAiModels200ResponseWithDefaults instantiates a new GetAiModels200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *GetAiModels200Response) GetData() []GetAiModels200ResponseDataInner`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *GetAiModels200Response) GetDataOk() (*[]GetAiModels200ResponseDataInner, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *GetAiModels200Response) SetData(v []GetAiModels200ResponseDataInner)`

SetData sets Data field to given value.

### HasData

`func (o *GetAiModels200Response) HasData() bool`

HasData returns a boolean if a field has been set.

### GetMeta

`func (o *GetAiModels200Response) GetMeta() GetAiModels200ResponseMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *GetAiModels200Response) GetMetaOk() (*GetAiModels200ResponseMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *GetAiModels200Response) SetMeta(v GetAiModels200ResponseMeta)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *GetAiModels200Response) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


