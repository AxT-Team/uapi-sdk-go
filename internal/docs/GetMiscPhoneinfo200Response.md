# GetMiscPhoneinfo200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AreaCode** | Pointer to **string** | 归属城市的固定电话区号，带前导 0 的字符串（如 &#x60;010&#x60;、&#x60;0755&#x60;）。直辖市统一返回北京 &#x60;010&#x60;、上海 &#x60;021&#x60;、天津 &#x60;022&#x60;、重庆 &#x60;023&#x60;；港澳台、特殊号段或无法识别城市时返回空字符串。 | [optional] 
**City** | Pointer to **string** |  | [optional] 
**Province** | Pointer to **string** |  | [optional] 
**Sp** | Pointer to **string** | 运营商名称。 | [optional] 

## Methods

### NewGetMiscPhoneinfo200Response

`func NewGetMiscPhoneinfo200Response() *GetMiscPhoneinfo200Response`

NewGetMiscPhoneinfo200Response instantiates a new GetMiscPhoneinfo200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetMiscPhoneinfo200ResponseWithDefaults

`func NewGetMiscPhoneinfo200ResponseWithDefaults() *GetMiscPhoneinfo200Response`

NewGetMiscPhoneinfo200ResponseWithDefaults instantiates a new GetMiscPhoneinfo200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAreaCode

`func (o *GetMiscPhoneinfo200Response) GetAreaCode() string`

GetAreaCode returns the AreaCode field if non-nil, zero value otherwise.

### GetAreaCodeOk

`func (o *GetMiscPhoneinfo200Response) GetAreaCodeOk() (*string, bool)`

GetAreaCodeOk returns a tuple with the AreaCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAreaCode

`func (o *GetMiscPhoneinfo200Response) SetAreaCode(v string)`

SetAreaCode sets AreaCode field to given value.

### HasAreaCode

`func (o *GetMiscPhoneinfo200Response) HasAreaCode() bool`

HasAreaCode returns a boolean if a field has been set.

### GetCity

`func (o *GetMiscPhoneinfo200Response) GetCity() string`

GetCity returns the City field if non-nil, zero value otherwise.

### GetCityOk

`func (o *GetMiscPhoneinfo200Response) GetCityOk() (*string, bool)`

GetCityOk returns a tuple with the City field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCity

`func (o *GetMiscPhoneinfo200Response) SetCity(v string)`

SetCity sets City field to given value.

### HasCity

`func (o *GetMiscPhoneinfo200Response) HasCity() bool`

HasCity returns a boolean if a field has been set.

### GetProvince

`func (o *GetMiscPhoneinfo200Response) GetProvince() string`

GetProvince returns the Province field if non-nil, zero value otherwise.

### GetProvinceOk

`func (o *GetMiscPhoneinfo200Response) GetProvinceOk() (*string, bool)`

GetProvinceOk returns a tuple with the Province field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProvince

`func (o *GetMiscPhoneinfo200Response) SetProvince(v string)`

SetProvince sets Province field to given value.

### HasProvince

`func (o *GetMiscPhoneinfo200Response) HasProvince() bool`

HasProvince returns a boolean if a field has been set.

### GetSp

`func (o *GetMiscPhoneinfo200Response) GetSp() string`

GetSp returns the Sp field if non-nil, zero value otherwise.

### GetSpOk

`func (o *GetMiscPhoneinfo200Response) GetSpOk() (*string, bool)`

GetSpOk returns a tuple with the Sp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSp

`func (o *GetMiscPhoneinfo200Response) SetSp(v string)`

SetSp sets Sp field to given value.

### HasSp

`func (o *GetMiscPhoneinfo200Response) HasSp() bool`

HasSp returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


