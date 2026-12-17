# GetAiModels200ResponseMeta

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**GeneratedAt** | Pointer to **string** | 目录快照的生成时间。 | [optional] 
**HasMore** | Pointer to **bool** | 是否还有下一页。 | [optional] 
**Limit** | Pointer to **int32** | 单次请求数量上限。 | [optional] 
**Page** | Pointer to **int32** | 当前页码。 | [optional] 
**Returned** | Pointer to **int32** | 本次实际返回的数量。 | [optional] 
**Stale** | Pointer to **bool** | 当前目录数据是否陈旧（长时间未更新）。 | [optional] 
**Total** | Pointer to **int32** | 符合条件的总模型数。 | [optional] 

## Methods

### NewGetAiModels200ResponseMeta

`func NewGetAiModels200ResponseMeta() *GetAiModels200ResponseMeta`

NewGetAiModels200ResponseMeta instantiates a new GetAiModels200ResponseMeta object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetAiModels200ResponseMetaWithDefaults

`func NewGetAiModels200ResponseMetaWithDefaults() *GetAiModels200ResponseMeta`

NewGetAiModels200ResponseMetaWithDefaults instantiates a new GetAiModels200ResponseMeta object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetGeneratedAt

`func (o *GetAiModels200ResponseMeta) GetGeneratedAt() string`

GetGeneratedAt returns the GeneratedAt field if non-nil, zero value otherwise.

### GetGeneratedAtOk

`func (o *GetAiModels200ResponseMeta) GetGeneratedAtOk() (*string, bool)`

GetGeneratedAtOk returns a tuple with the GeneratedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGeneratedAt

`func (o *GetAiModels200ResponseMeta) SetGeneratedAt(v string)`

SetGeneratedAt sets GeneratedAt field to given value.

### HasGeneratedAt

`func (o *GetAiModels200ResponseMeta) HasGeneratedAt() bool`

HasGeneratedAt returns a boolean if a field has been set.

### GetHasMore

`func (o *GetAiModels200ResponseMeta) GetHasMore() bool`

GetHasMore returns the HasMore field if non-nil, zero value otherwise.

### GetHasMoreOk

`func (o *GetAiModels200ResponseMeta) GetHasMoreOk() (*bool, bool)`

GetHasMoreOk returns a tuple with the HasMore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasMore

`func (o *GetAiModels200ResponseMeta) SetHasMore(v bool)`

SetHasMore sets HasMore field to given value.

### HasHasMore

`func (o *GetAiModels200ResponseMeta) HasHasMore() bool`

HasHasMore returns a boolean if a field has been set.

### GetLimit

`func (o *GetAiModels200ResponseMeta) GetLimit() int32`

GetLimit returns the Limit field if non-nil, zero value otherwise.

### GetLimitOk

`func (o *GetAiModels200ResponseMeta) GetLimitOk() (*int32, bool)`

GetLimitOk returns a tuple with the Limit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimit

`func (o *GetAiModels200ResponseMeta) SetLimit(v int32)`

SetLimit sets Limit field to given value.

### HasLimit

`func (o *GetAiModels200ResponseMeta) HasLimit() bool`

HasLimit returns a boolean if a field has been set.

### GetPage

`func (o *GetAiModels200ResponseMeta) GetPage() int32`

GetPage returns the Page field if non-nil, zero value otherwise.

### GetPageOk

`func (o *GetAiModels200ResponseMeta) GetPageOk() (*int32, bool)`

GetPageOk returns a tuple with the Page field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPage

`func (o *GetAiModels200ResponseMeta) SetPage(v int32)`

SetPage sets Page field to given value.

### HasPage

`func (o *GetAiModels200ResponseMeta) HasPage() bool`

HasPage returns a boolean if a field has been set.

### GetReturned

`func (o *GetAiModels200ResponseMeta) GetReturned() int32`

GetReturned returns the Returned field if non-nil, zero value otherwise.

### GetReturnedOk

`func (o *GetAiModels200ResponseMeta) GetReturnedOk() (*int32, bool)`

GetReturnedOk returns a tuple with the Returned field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReturned

`func (o *GetAiModels200ResponseMeta) SetReturned(v int32)`

SetReturned sets Returned field to given value.

### HasReturned

`func (o *GetAiModels200ResponseMeta) HasReturned() bool`

HasReturned returns a boolean if a field has been set.

### GetStale

`func (o *GetAiModels200ResponseMeta) GetStale() bool`

GetStale returns the Stale field if non-nil, zero value otherwise.

### GetStaleOk

`func (o *GetAiModels200ResponseMeta) GetStaleOk() (*bool, bool)`

GetStaleOk returns a tuple with the Stale field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStale

`func (o *GetAiModels200ResponseMeta) SetStale(v bool)`

SetStale sets Stale field to given value.

### HasStale

`func (o *GetAiModels200ResponseMeta) HasStale() bool`

HasStale returns a boolean if a field has been set.

### GetTotal

`func (o *GetAiModels200ResponseMeta) GetTotal() int32`

GetTotal returns the Total field if non-nil, zero value otherwise.

### GetTotalOk

`func (o *GetAiModels200ResponseMeta) GetTotalOk() (*int32, bool)`

GetTotalOk returns a tuple with the Total field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotal

`func (o *GetAiModels200ResponseMeta) SetTotal(v int32)`

SetTotal sets Total field to given value.

### HasTotal

`func (o *GetAiModels200ResponseMeta) HasTotal() bool`

HasTotal returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


