# GetFoodRecipe200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Count** | Pointer to **int32** |  | [optional] 
**Items** | Pointer to [**[]GetFoodRecipe200ResponseItemsInner**](GetFoodRecipe200ResponseItemsInner.md) |  | [optional] 
**Keyword** | Pointer to **string** |  | [optional] 

## Methods

### NewGetFoodRecipe200Response

`func NewGetFoodRecipe200Response() *GetFoodRecipe200Response`

NewGetFoodRecipe200Response instantiates a new GetFoodRecipe200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetFoodRecipe200ResponseWithDefaults

`func NewGetFoodRecipe200ResponseWithDefaults() *GetFoodRecipe200Response`

NewGetFoodRecipe200ResponseWithDefaults instantiates a new GetFoodRecipe200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCount

`func (o *GetFoodRecipe200Response) GetCount() int32`

GetCount returns the Count field if non-nil, zero value otherwise.

### GetCountOk

`func (o *GetFoodRecipe200Response) GetCountOk() (*int32, bool)`

GetCountOk returns a tuple with the Count field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCount

`func (o *GetFoodRecipe200Response) SetCount(v int32)`

SetCount sets Count field to given value.

### HasCount

`func (o *GetFoodRecipe200Response) HasCount() bool`

HasCount returns a boolean if a field has been set.

### GetItems

`func (o *GetFoodRecipe200Response) GetItems() []GetFoodRecipe200ResponseItemsInner`

GetItems returns the Items field if non-nil, zero value otherwise.

### GetItemsOk

`func (o *GetFoodRecipe200Response) GetItemsOk() (*[]GetFoodRecipe200ResponseItemsInner, bool)`

GetItemsOk returns a tuple with the Items field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetItems

`func (o *GetFoodRecipe200Response) SetItems(v []GetFoodRecipe200ResponseItemsInner)`

SetItems sets Items field to given value.

### HasItems

`func (o *GetFoodRecipe200Response) HasItems() bool`

HasItems returns a boolean if a field has been set.

### GetKeyword

`func (o *GetFoodRecipe200Response) GetKeyword() string`

GetKeyword returns the Keyword field if non-nil, zero value otherwise.

### GetKeywordOk

`func (o *GetFoodRecipe200Response) GetKeywordOk() (*string, bool)`

GetKeywordOk returns a tuple with the Keyword field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeyword

`func (o *GetFoodRecipe200Response) SetKeyword(v string)`

SetKeyword sets Keyword field to given value.

### HasKeyword

`func (o *GetFoodRecipe200Response) HasKeyword() bool`

HasKeyword returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


