# GetBillingBalance200ResponseLimitsInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Limit** | Pointer to **int32** |  | [optional] 
**Name** | Pointer to **string** |  | [optional] 
**Remaining** | Pointer to **int32** |  | [optional] 
**ResetAfterSeconds** | Pointer to **int32** |  | [optional] 
**ResetAt** | Pointer to **string** |  | [optional] 
**Unit** | Pointer to **string** |  | [optional] 
**Used** | Pointer to **int32** |  | [optional] 
**WindowSeconds** | Pointer to **int32** |  | [optional] 

## Methods

### NewGetBillingBalance200ResponseLimitsInner

`func NewGetBillingBalance200ResponseLimitsInner() *GetBillingBalance200ResponseLimitsInner`

NewGetBillingBalance200ResponseLimitsInner instantiates a new GetBillingBalance200ResponseLimitsInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetBillingBalance200ResponseLimitsInnerWithDefaults

`func NewGetBillingBalance200ResponseLimitsInnerWithDefaults() *GetBillingBalance200ResponseLimitsInner`

NewGetBillingBalance200ResponseLimitsInnerWithDefaults instantiates a new GetBillingBalance200ResponseLimitsInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLimit

`func (o *GetBillingBalance200ResponseLimitsInner) GetLimit() int32`

GetLimit returns the Limit field if non-nil, zero value otherwise.

### GetLimitOk

`func (o *GetBillingBalance200ResponseLimitsInner) GetLimitOk() (*int32, bool)`

GetLimitOk returns a tuple with the Limit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimit

`func (o *GetBillingBalance200ResponseLimitsInner) SetLimit(v int32)`

SetLimit sets Limit field to given value.

### HasLimit

`func (o *GetBillingBalance200ResponseLimitsInner) HasLimit() bool`

HasLimit returns a boolean if a field has been set.

### GetName

`func (o *GetBillingBalance200ResponseLimitsInner) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *GetBillingBalance200ResponseLimitsInner) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *GetBillingBalance200ResponseLimitsInner) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *GetBillingBalance200ResponseLimitsInner) HasName() bool`

HasName returns a boolean if a field has been set.

### GetRemaining

`func (o *GetBillingBalance200ResponseLimitsInner) GetRemaining() int32`

GetRemaining returns the Remaining field if non-nil, zero value otherwise.

### GetRemainingOk

`func (o *GetBillingBalance200ResponseLimitsInner) GetRemainingOk() (*int32, bool)`

GetRemainingOk returns a tuple with the Remaining field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRemaining

`func (o *GetBillingBalance200ResponseLimitsInner) SetRemaining(v int32)`

SetRemaining sets Remaining field to given value.

### HasRemaining

`func (o *GetBillingBalance200ResponseLimitsInner) HasRemaining() bool`

HasRemaining returns a boolean if a field has been set.

### GetResetAfterSeconds

`func (o *GetBillingBalance200ResponseLimitsInner) GetResetAfterSeconds() int32`

GetResetAfterSeconds returns the ResetAfterSeconds field if non-nil, zero value otherwise.

### GetResetAfterSecondsOk

`func (o *GetBillingBalance200ResponseLimitsInner) GetResetAfterSecondsOk() (*int32, bool)`

GetResetAfterSecondsOk returns a tuple with the ResetAfterSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResetAfterSeconds

`func (o *GetBillingBalance200ResponseLimitsInner) SetResetAfterSeconds(v int32)`

SetResetAfterSeconds sets ResetAfterSeconds field to given value.

### HasResetAfterSeconds

`func (o *GetBillingBalance200ResponseLimitsInner) HasResetAfterSeconds() bool`

HasResetAfterSeconds returns a boolean if a field has been set.

### GetResetAt

`func (o *GetBillingBalance200ResponseLimitsInner) GetResetAt() string`

GetResetAt returns the ResetAt field if non-nil, zero value otherwise.

### GetResetAtOk

`func (o *GetBillingBalance200ResponseLimitsInner) GetResetAtOk() (*string, bool)`

GetResetAtOk returns a tuple with the ResetAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResetAt

`func (o *GetBillingBalance200ResponseLimitsInner) SetResetAt(v string)`

SetResetAt sets ResetAt field to given value.

### HasResetAt

`func (o *GetBillingBalance200ResponseLimitsInner) HasResetAt() bool`

HasResetAt returns a boolean if a field has been set.

### GetUnit

`func (o *GetBillingBalance200ResponseLimitsInner) GetUnit() string`

GetUnit returns the Unit field if non-nil, zero value otherwise.

### GetUnitOk

`func (o *GetBillingBalance200ResponseLimitsInner) GetUnitOk() (*string, bool)`

GetUnitOk returns a tuple with the Unit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnit

`func (o *GetBillingBalance200ResponseLimitsInner) SetUnit(v string)`

SetUnit sets Unit field to given value.

### HasUnit

`func (o *GetBillingBalance200ResponseLimitsInner) HasUnit() bool`

HasUnit returns a boolean if a field has been set.

### GetUsed

`func (o *GetBillingBalance200ResponseLimitsInner) GetUsed() int32`

GetUsed returns the Used field if non-nil, zero value otherwise.

### GetUsedOk

`func (o *GetBillingBalance200ResponseLimitsInner) GetUsedOk() (*int32, bool)`

GetUsedOk returns a tuple with the Used field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsed

`func (o *GetBillingBalance200ResponseLimitsInner) SetUsed(v int32)`

SetUsed sets Used field to given value.

### HasUsed

`func (o *GetBillingBalance200ResponseLimitsInner) HasUsed() bool`

HasUsed returns a boolean if a field has been set.

### GetWindowSeconds

`func (o *GetBillingBalance200ResponseLimitsInner) GetWindowSeconds() int32`

GetWindowSeconds returns the WindowSeconds field if non-nil, zero value otherwise.

### GetWindowSecondsOk

`func (o *GetBillingBalance200ResponseLimitsInner) GetWindowSecondsOk() (*int32, bool)`

GetWindowSecondsOk returns a tuple with the WindowSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWindowSeconds

`func (o *GetBillingBalance200ResponseLimitsInner) SetWindowSeconds(v int32)`

SetWindowSeconds sets WindowSeconds field to given value.

### HasWindowSeconds

`func (o *GetBillingBalance200ResponseLimitsInner) HasWindowSeconds() bool`

HasWindowSeconds returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


