# GetFoodIngredient200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Count** | Pointer to **int32** |  | [optional] 
**Items** | Pointer to [**[]GetFoodIngredient200ResponseItemsInner**](GetFoodIngredient200ResponseItemsInner.md) |  | [optional] 
**Keyword** | Pointer to **string** |  | [optional] 
**TotalPages** | Pointer to **int32** |  | [optional] 

## Methods

### NewGetFoodIngredient200Response

`func NewGetFoodIngredient200Response() *GetFoodIngredient200Response`

NewGetFoodIngredient200Response instantiates a new GetFoodIngredient200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetFoodIngredient200ResponseWithDefaults

`func NewGetFoodIngredient200ResponseWithDefaults() *GetFoodIngredient200Response`

NewGetFoodIngredient200ResponseWithDefaults instantiates a new GetFoodIngredient200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCount

`func (o *GetFoodIngredient200Response) GetCount() int32`

GetCount returns the Count field if non-nil, zero value otherwise.

### GetCountOk

`func (o *GetFoodIngredient200Response) GetCountOk() (*int32, bool)`

GetCountOk returns a tuple with the Count field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCount

`func (o *GetFoodIngredient200Response) SetCount(v int32)`

SetCount sets Count field to given value.

### HasCount

`func (o *GetFoodIngredient200Response) HasCount() bool`

HasCount returns a boolean if a field has been set.

### GetItems

`func (o *GetFoodIngredient200Response) GetItems() []GetFoodIngredient200ResponseItemsInner`

GetItems returns the Items field if non-nil, zero value otherwise.

### GetItemsOk

`func (o *GetFoodIngredient200Response) GetItemsOk() (*[]GetFoodIngredient200ResponseItemsInner, bool)`

GetItemsOk returns a tuple with the Items field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetItems

`func (o *GetFoodIngredient200Response) SetItems(v []GetFoodIngredient200ResponseItemsInner)`

SetItems sets Items field to given value.

### HasItems

`func (o *GetFoodIngredient200Response) HasItems() bool`

HasItems returns a boolean if a field has been set.

### GetKeyword

`func (o *GetFoodIngredient200Response) GetKeyword() string`

GetKeyword returns the Keyword field if non-nil, zero value otherwise.

### GetKeywordOk

`func (o *GetFoodIngredient200Response) GetKeywordOk() (*string, bool)`

GetKeywordOk returns a tuple with the Keyword field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeyword

`func (o *GetFoodIngredient200Response) SetKeyword(v string)`

SetKeyword sets Keyword field to given value.

### HasKeyword

`func (o *GetFoodIngredient200Response) HasKeyword() bool`

HasKeyword returns a boolean if a field has been set.

### GetTotalPages

`func (o *GetFoodIngredient200Response) GetTotalPages() int32`

GetTotalPages returns the TotalPages field if non-nil, zero value otherwise.

### GetTotalPagesOk

`func (o *GetFoodIngredient200Response) GetTotalPagesOk() (*int32, bool)`

GetTotalPagesOk returns a tuple with the TotalPages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalPages

`func (o *GetFoodIngredient200Response) SetTotalPages(v int32)`

SetTotalPages sets TotalPages field to given value.

### HasTotalPages

`func (o *GetFoodIngredient200Response) HasTotalPages() bool`

HasTotalPages returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


