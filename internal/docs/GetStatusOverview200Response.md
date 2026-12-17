# GetStatusOverview200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApiCategories** | Pointer to **[]map[string]interface{}** |  | [optional] 
**History** | Pointer to **[]map[string]interface{}** |  | [optional] 
**LastUpdate** | Pointer to **string** | 最近更新时间 | [optional] 
**Services** | Pointer to **[]map[string]interface{}** |  | [optional] 
**Status** | Pointer to **string** | 整体健康状态 | [optional] 
**Uptime** | Pointer to **map[string]interface{}** |  | [optional] 

## Methods

### NewGetStatusOverview200Response

`func NewGetStatusOverview200Response() *GetStatusOverview200Response`

NewGetStatusOverview200Response instantiates a new GetStatusOverview200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetStatusOverview200ResponseWithDefaults

`func NewGetStatusOverview200ResponseWithDefaults() *GetStatusOverview200Response`

NewGetStatusOverview200ResponseWithDefaults instantiates a new GetStatusOverview200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApiCategories

`func (o *GetStatusOverview200Response) GetApiCategories() []map[string]interface{}`

GetApiCategories returns the ApiCategories field if non-nil, zero value otherwise.

### GetApiCategoriesOk

`func (o *GetStatusOverview200Response) GetApiCategoriesOk() (*[]map[string]interface{}, bool)`

GetApiCategoriesOk returns a tuple with the ApiCategories field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiCategories

`func (o *GetStatusOverview200Response) SetApiCategories(v []map[string]interface{})`

SetApiCategories sets ApiCategories field to given value.

### HasApiCategories

`func (o *GetStatusOverview200Response) HasApiCategories() bool`

HasApiCategories returns a boolean if a field has been set.

### GetHistory

`func (o *GetStatusOverview200Response) GetHistory() []map[string]interface{}`

GetHistory returns the History field if non-nil, zero value otherwise.

### GetHistoryOk

`func (o *GetStatusOverview200Response) GetHistoryOk() (*[]map[string]interface{}, bool)`

GetHistoryOk returns a tuple with the History field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHistory

`func (o *GetStatusOverview200Response) SetHistory(v []map[string]interface{})`

SetHistory sets History field to given value.

### HasHistory

`func (o *GetStatusOverview200Response) HasHistory() bool`

HasHistory returns a boolean if a field has been set.

### GetLastUpdate

`func (o *GetStatusOverview200Response) GetLastUpdate() string`

GetLastUpdate returns the LastUpdate field if non-nil, zero value otherwise.

### GetLastUpdateOk

`func (o *GetStatusOverview200Response) GetLastUpdateOk() (*string, bool)`

GetLastUpdateOk returns a tuple with the LastUpdate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastUpdate

`func (o *GetStatusOverview200Response) SetLastUpdate(v string)`

SetLastUpdate sets LastUpdate field to given value.

### HasLastUpdate

`func (o *GetStatusOverview200Response) HasLastUpdate() bool`

HasLastUpdate returns a boolean if a field has been set.

### GetServices

`func (o *GetStatusOverview200Response) GetServices() []map[string]interface{}`

GetServices returns the Services field if non-nil, zero value otherwise.

### GetServicesOk

`func (o *GetStatusOverview200Response) GetServicesOk() (*[]map[string]interface{}, bool)`

GetServicesOk returns a tuple with the Services field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServices

`func (o *GetStatusOverview200Response) SetServices(v []map[string]interface{})`

SetServices sets Services field to given value.

### HasServices

`func (o *GetStatusOverview200Response) HasServices() bool`

HasServices returns a boolean if a field has been set.

### GetStatus

`func (o *GetStatusOverview200Response) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *GetStatusOverview200Response) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *GetStatusOverview200Response) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *GetStatusOverview200Response) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetUptime

`func (o *GetStatusOverview200Response) GetUptime() map[string]interface{}`

GetUptime returns the Uptime field if non-nil, zero value otherwise.

### GetUptimeOk

`func (o *GetStatusOverview200Response) GetUptimeOk() (*map[string]interface{}, bool)`

GetUptimeOk returns a tuple with the Uptime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUptime

`func (o *GetStatusOverview200Response) SetUptime(v map[string]interface{})`

SetUptime sets Uptime field to given value.

### HasUptime

`func (o *GetStatusOverview200Response) HasUptime() bool`

HasUptime returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


