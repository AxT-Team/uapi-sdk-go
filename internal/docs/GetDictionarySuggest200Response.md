# GetDictionarySuggest200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Count** | Pointer to **int32** |  | [optional] 
**Query** | Pointer to **string** |  | [optional] 
**Suggestions** | Pointer to [**[]GetDictionarySuggest200ResponseSuggestionsInner**](GetDictionarySuggest200ResponseSuggestionsInner.md) |  | [optional] 

## Methods

### NewGetDictionarySuggest200Response

`func NewGetDictionarySuggest200Response() *GetDictionarySuggest200Response`

NewGetDictionarySuggest200Response instantiates a new GetDictionarySuggest200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetDictionarySuggest200ResponseWithDefaults

`func NewGetDictionarySuggest200ResponseWithDefaults() *GetDictionarySuggest200Response`

NewGetDictionarySuggest200ResponseWithDefaults instantiates a new GetDictionarySuggest200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCount

`func (o *GetDictionarySuggest200Response) GetCount() int32`

GetCount returns the Count field if non-nil, zero value otherwise.

### GetCountOk

`func (o *GetDictionarySuggest200Response) GetCountOk() (*int32, bool)`

GetCountOk returns a tuple with the Count field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCount

`func (o *GetDictionarySuggest200Response) SetCount(v int32)`

SetCount sets Count field to given value.

### HasCount

`func (o *GetDictionarySuggest200Response) HasCount() bool`

HasCount returns a boolean if a field has been set.

### GetQuery

`func (o *GetDictionarySuggest200Response) GetQuery() string`

GetQuery returns the Query field if non-nil, zero value otherwise.

### GetQueryOk

`func (o *GetDictionarySuggest200Response) GetQueryOk() (*string, bool)`

GetQueryOk returns a tuple with the Query field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuery

`func (o *GetDictionarySuggest200Response) SetQuery(v string)`

SetQuery sets Query field to given value.

### HasQuery

`func (o *GetDictionarySuggest200Response) HasQuery() bool`

HasQuery returns a boolean if a field has been set.

### GetSuggestions

`func (o *GetDictionarySuggest200Response) GetSuggestions() []GetDictionarySuggest200ResponseSuggestionsInner`

GetSuggestions returns the Suggestions field if non-nil, zero value otherwise.

### GetSuggestionsOk

`func (o *GetDictionarySuggest200Response) GetSuggestionsOk() (*[]GetDictionarySuggest200ResponseSuggestionsInner, bool)`

GetSuggestionsOk returns a tuple with the Suggestions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSuggestions

`func (o *GetDictionarySuggest200Response) SetSuggestions(v []GetDictionarySuggest200ResponseSuggestionsInner)`

SetSuggestions sets Suggestions field to given value.

### HasSuggestions

`func (o *GetDictionarySuggest200Response) HasSuggestions() bool`

HasSuggestions returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


