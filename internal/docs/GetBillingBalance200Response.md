# GetBillingBalance200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AccountId** | Pointer to **int32** |  | [optional] 
**ActiveQuotaBuckets** | Pointer to **int32** |  | [optional] 
**Authenticated** | Pointer to **bool** |  | [optional] 
**Balance** | Pointer to **int32** |  | [optional] 
**BalanceFallback** | Pointer to **bool** |  | [optional] 
**BalanceLimit** | Pointer to **int32** |  | [optional] 
**BalanceRemaining** | Pointer to **int32** |  | [optional] 
**CreditsLimit** | Pointer to **int32** |  | [optional] 
**CreditsRemaining** | Pointer to **int32** |  | [optional] 
**CreditsUsed** | Pointer to **int32** |  | [optional] 
**Currency** | Pointer to **string** |  | [optional] 
**DefaultStopOnEmpty** | Pointer to **bool** |  | [optional] 
**Limits** | Pointer to [**[]GetBillingBalance200ResponseLimitsInner**](GetBillingBalance200ResponseLimitsInner.md) |  | [optional] 
**QuotaBuckets** | Pointer to [**[]GetBillingBalance200ResponseQuotaBucketsInner**](GetBillingBalance200ResponseQuotaBucketsInner.md) |  | [optional] 
**QuotaLimit** | Pointer to **int32** |  | [optional] 
**QuotaRemaining** | Pointer to **int32** |  | [optional] 
**QuotaResetAt** | Pointer to **string** |  | [optional] 
**QuotaUsed** | Pointer to **int32** |  | [optional] 
**QuotaWindowSeconds** | Pointer to **int32** |  | [optional] 
**Source** | Pointer to **string** |  | [optional] 
**Unit** | Pointer to **string** |  | [optional] 
**VisitorQuotaLimit** | Pointer to **int32** |  | [optional] 
**VisitorQuotaRemaining** | Pointer to **int32** |  | [optional] 
**VisitorQuotaResetAt** | Pointer to **string** |  | [optional] 
**VisitorQuotaUsed** | Pointer to **int32** |  | [optional] 

## Methods

### NewGetBillingBalance200Response

`func NewGetBillingBalance200Response() *GetBillingBalance200Response`

NewGetBillingBalance200Response instantiates a new GetBillingBalance200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetBillingBalance200ResponseWithDefaults

`func NewGetBillingBalance200ResponseWithDefaults() *GetBillingBalance200Response`

NewGetBillingBalance200ResponseWithDefaults instantiates a new GetBillingBalance200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccountId

`func (o *GetBillingBalance200Response) GetAccountId() int32`

GetAccountId returns the AccountId field if non-nil, zero value otherwise.

### GetAccountIdOk

`func (o *GetBillingBalance200Response) GetAccountIdOk() (*int32, bool)`

GetAccountIdOk returns a tuple with the AccountId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountId

`func (o *GetBillingBalance200Response) SetAccountId(v int32)`

SetAccountId sets AccountId field to given value.

### HasAccountId

`func (o *GetBillingBalance200Response) HasAccountId() bool`

HasAccountId returns a boolean if a field has been set.

### GetActiveQuotaBuckets

`func (o *GetBillingBalance200Response) GetActiveQuotaBuckets() int32`

GetActiveQuotaBuckets returns the ActiveQuotaBuckets field if non-nil, zero value otherwise.

### GetActiveQuotaBucketsOk

`func (o *GetBillingBalance200Response) GetActiveQuotaBucketsOk() (*int32, bool)`

GetActiveQuotaBucketsOk returns a tuple with the ActiveQuotaBuckets field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActiveQuotaBuckets

`func (o *GetBillingBalance200Response) SetActiveQuotaBuckets(v int32)`

SetActiveQuotaBuckets sets ActiveQuotaBuckets field to given value.

### HasActiveQuotaBuckets

`func (o *GetBillingBalance200Response) HasActiveQuotaBuckets() bool`

HasActiveQuotaBuckets returns a boolean if a field has been set.

### GetAuthenticated

`func (o *GetBillingBalance200Response) GetAuthenticated() bool`

GetAuthenticated returns the Authenticated field if non-nil, zero value otherwise.

### GetAuthenticatedOk

`func (o *GetBillingBalance200Response) GetAuthenticatedOk() (*bool, bool)`

GetAuthenticatedOk returns a tuple with the Authenticated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthenticated

`func (o *GetBillingBalance200Response) SetAuthenticated(v bool)`

SetAuthenticated sets Authenticated field to given value.

### HasAuthenticated

`func (o *GetBillingBalance200Response) HasAuthenticated() bool`

HasAuthenticated returns a boolean if a field has been set.

### GetBalance

`func (o *GetBillingBalance200Response) GetBalance() int32`

GetBalance returns the Balance field if non-nil, zero value otherwise.

### GetBalanceOk

`func (o *GetBillingBalance200Response) GetBalanceOk() (*int32, bool)`

GetBalanceOk returns a tuple with the Balance field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBalance

`func (o *GetBillingBalance200Response) SetBalance(v int32)`

SetBalance sets Balance field to given value.

### HasBalance

`func (o *GetBillingBalance200Response) HasBalance() bool`

HasBalance returns a boolean if a field has been set.

### GetBalanceFallback

`func (o *GetBillingBalance200Response) GetBalanceFallback() bool`

GetBalanceFallback returns the BalanceFallback field if non-nil, zero value otherwise.

### GetBalanceFallbackOk

`func (o *GetBillingBalance200Response) GetBalanceFallbackOk() (*bool, bool)`

GetBalanceFallbackOk returns a tuple with the BalanceFallback field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBalanceFallback

`func (o *GetBillingBalance200Response) SetBalanceFallback(v bool)`

SetBalanceFallback sets BalanceFallback field to given value.

### HasBalanceFallback

`func (o *GetBillingBalance200Response) HasBalanceFallback() bool`

HasBalanceFallback returns a boolean if a field has been set.

### GetBalanceLimit

`func (o *GetBillingBalance200Response) GetBalanceLimit() int32`

GetBalanceLimit returns the BalanceLimit field if non-nil, zero value otherwise.

### GetBalanceLimitOk

`func (o *GetBillingBalance200Response) GetBalanceLimitOk() (*int32, bool)`

GetBalanceLimitOk returns a tuple with the BalanceLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBalanceLimit

`func (o *GetBillingBalance200Response) SetBalanceLimit(v int32)`

SetBalanceLimit sets BalanceLimit field to given value.

### HasBalanceLimit

`func (o *GetBillingBalance200Response) HasBalanceLimit() bool`

HasBalanceLimit returns a boolean if a field has been set.

### GetBalanceRemaining

`func (o *GetBillingBalance200Response) GetBalanceRemaining() int32`

GetBalanceRemaining returns the BalanceRemaining field if non-nil, zero value otherwise.

### GetBalanceRemainingOk

`func (o *GetBillingBalance200Response) GetBalanceRemainingOk() (*int32, bool)`

GetBalanceRemainingOk returns a tuple with the BalanceRemaining field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBalanceRemaining

`func (o *GetBillingBalance200Response) SetBalanceRemaining(v int32)`

SetBalanceRemaining sets BalanceRemaining field to given value.

### HasBalanceRemaining

`func (o *GetBillingBalance200Response) HasBalanceRemaining() bool`

HasBalanceRemaining returns a boolean if a field has been set.

### GetCreditsLimit

`func (o *GetBillingBalance200Response) GetCreditsLimit() int32`

GetCreditsLimit returns the CreditsLimit field if non-nil, zero value otherwise.

### GetCreditsLimitOk

`func (o *GetBillingBalance200Response) GetCreditsLimitOk() (*int32, bool)`

GetCreditsLimitOk returns a tuple with the CreditsLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreditsLimit

`func (o *GetBillingBalance200Response) SetCreditsLimit(v int32)`

SetCreditsLimit sets CreditsLimit field to given value.

### HasCreditsLimit

`func (o *GetBillingBalance200Response) HasCreditsLimit() bool`

HasCreditsLimit returns a boolean if a field has been set.

### GetCreditsRemaining

`func (o *GetBillingBalance200Response) GetCreditsRemaining() int32`

GetCreditsRemaining returns the CreditsRemaining field if non-nil, zero value otherwise.

### GetCreditsRemainingOk

`func (o *GetBillingBalance200Response) GetCreditsRemainingOk() (*int32, bool)`

GetCreditsRemainingOk returns a tuple with the CreditsRemaining field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreditsRemaining

`func (o *GetBillingBalance200Response) SetCreditsRemaining(v int32)`

SetCreditsRemaining sets CreditsRemaining field to given value.

### HasCreditsRemaining

`func (o *GetBillingBalance200Response) HasCreditsRemaining() bool`

HasCreditsRemaining returns a boolean if a field has been set.

### GetCreditsUsed

`func (o *GetBillingBalance200Response) GetCreditsUsed() int32`

GetCreditsUsed returns the CreditsUsed field if non-nil, zero value otherwise.

### GetCreditsUsedOk

`func (o *GetBillingBalance200Response) GetCreditsUsedOk() (*int32, bool)`

GetCreditsUsedOk returns a tuple with the CreditsUsed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreditsUsed

`func (o *GetBillingBalance200Response) SetCreditsUsed(v int32)`

SetCreditsUsed sets CreditsUsed field to given value.

### HasCreditsUsed

`func (o *GetBillingBalance200Response) HasCreditsUsed() bool`

HasCreditsUsed returns a boolean if a field has been set.

### GetCurrency

`func (o *GetBillingBalance200Response) GetCurrency() string`

GetCurrency returns the Currency field if non-nil, zero value otherwise.

### GetCurrencyOk

`func (o *GetBillingBalance200Response) GetCurrencyOk() (*string, bool)`

GetCurrencyOk returns a tuple with the Currency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrency

`func (o *GetBillingBalance200Response) SetCurrency(v string)`

SetCurrency sets Currency field to given value.

### HasCurrency

`func (o *GetBillingBalance200Response) HasCurrency() bool`

HasCurrency returns a boolean if a field has been set.

### GetDefaultStopOnEmpty

`func (o *GetBillingBalance200Response) GetDefaultStopOnEmpty() bool`

GetDefaultStopOnEmpty returns the DefaultStopOnEmpty field if non-nil, zero value otherwise.

### GetDefaultStopOnEmptyOk

`func (o *GetBillingBalance200Response) GetDefaultStopOnEmptyOk() (*bool, bool)`

GetDefaultStopOnEmptyOk returns a tuple with the DefaultStopOnEmpty field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultStopOnEmpty

`func (o *GetBillingBalance200Response) SetDefaultStopOnEmpty(v bool)`

SetDefaultStopOnEmpty sets DefaultStopOnEmpty field to given value.

### HasDefaultStopOnEmpty

`func (o *GetBillingBalance200Response) HasDefaultStopOnEmpty() bool`

HasDefaultStopOnEmpty returns a boolean if a field has been set.

### GetLimits

`func (o *GetBillingBalance200Response) GetLimits() []GetBillingBalance200ResponseLimitsInner`

GetLimits returns the Limits field if non-nil, zero value otherwise.

### GetLimitsOk

`func (o *GetBillingBalance200Response) GetLimitsOk() (*[]GetBillingBalance200ResponseLimitsInner, bool)`

GetLimitsOk returns a tuple with the Limits field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimits

`func (o *GetBillingBalance200Response) SetLimits(v []GetBillingBalance200ResponseLimitsInner)`

SetLimits sets Limits field to given value.

### HasLimits

`func (o *GetBillingBalance200Response) HasLimits() bool`

HasLimits returns a boolean if a field has been set.

### GetQuotaBuckets

`func (o *GetBillingBalance200Response) GetQuotaBuckets() []GetBillingBalance200ResponseQuotaBucketsInner`

GetQuotaBuckets returns the QuotaBuckets field if non-nil, zero value otherwise.

### GetQuotaBucketsOk

`func (o *GetBillingBalance200Response) GetQuotaBucketsOk() (*[]GetBillingBalance200ResponseQuotaBucketsInner, bool)`

GetQuotaBucketsOk returns a tuple with the QuotaBuckets field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuotaBuckets

`func (o *GetBillingBalance200Response) SetQuotaBuckets(v []GetBillingBalance200ResponseQuotaBucketsInner)`

SetQuotaBuckets sets QuotaBuckets field to given value.

### HasQuotaBuckets

`func (o *GetBillingBalance200Response) HasQuotaBuckets() bool`

HasQuotaBuckets returns a boolean if a field has been set.

### GetQuotaLimit

`func (o *GetBillingBalance200Response) GetQuotaLimit() int32`

GetQuotaLimit returns the QuotaLimit field if non-nil, zero value otherwise.

### GetQuotaLimitOk

`func (o *GetBillingBalance200Response) GetQuotaLimitOk() (*int32, bool)`

GetQuotaLimitOk returns a tuple with the QuotaLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuotaLimit

`func (o *GetBillingBalance200Response) SetQuotaLimit(v int32)`

SetQuotaLimit sets QuotaLimit field to given value.

### HasQuotaLimit

`func (o *GetBillingBalance200Response) HasQuotaLimit() bool`

HasQuotaLimit returns a boolean if a field has been set.

### GetQuotaRemaining

`func (o *GetBillingBalance200Response) GetQuotaRemaining() int32`

GetQuotaRemaining returns the QuotaRemaining field if non-nil, zero value otherwise.

### GetQuotaRemainingOk

`func (o *GetBillingBalance200Response) GetQuotaRemainingOk() (*int32, bool)`

GetQuotaRemainingOk returns a tuple with the QuotaRemaining field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuotaRemaining

`func (o *GetBillingBalance200Response) SetQuotaRemaining(v int32)`

SetQuotaRemaining sets QuotaRemaining field to given value.

### HasQuotaRemaining

`func (o *GetBillingBalance200Response) HasQuotaRemaining() bool`

HasQuotaRemaining returns a boolean if a field has been set.

### GetQuotaResetAt

`func (o *GetBillingBalance200Response) GetQuotaResetAt() string`

GetQuotaResetAt returns the QuotaResetAt field if non-nil, zero value otherwise.

### GetQuotaResetAtOk

`func (o *GetBillingBalance200Response) GetQuotaResetAtOk() (*string, bool)`

GetQuotaResetAtOk returns a tuple with the QuotaResetAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuotaResetAt

`func (o *GetBillingBalance200Response) SetQuotaResetAt(v string)`

SetQuotaResetAt sets QuotaResetAt field to given value.

### HasQuotaResetAt

`func (o *GetBillingBalance200Response) HasQuotaResetAt() bool`

HasQuotaResetAt returns a boolean if a field has been set.

### GetQuotaUsed

`func (o *GetBillingBalance200Response) GetQuotaUsed() int32`

GetQuotaUsed returns the QuotaUsed field if non-nil, zero value otherwise.

### GetQuotaUsedOk

`func (o *GetBillingBalance200Response) GetQuotaUsedOk() (*int32, bool)`

GetQuotaUsedOk returns a tuple with the QuotaUsed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuotaUsed

`func (o *GetBillingBalance200Response) SetQuotaUsed(v int32)`

SetQuotaUsed sets QuotaUsed field to given value.

### HasQuotaUsed

`func (o *GetBillingBalance200Response) HasQuotaUsed() bool`

HasQuotaUsed returns a boolean if a field has been set.

### GetQuotaWindowSeconds

`func (o *GetBillingBalance200Response) GetQuotaWindowSeconds() int32`

GetQuotaWindowSeconds returns the QuotaWindowSeconds field if non-nil, zero value otherwise.

### GetQuotaWindowSecondsOk

`func (o *GetBillingBalance200Response) GetQuotaWindowSecondsOk() (*int32, bool)`

GetQuotaWindowSecondsOk returns a tuple with the QuotaWindowSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuotaWindowSeconds

`func (o *GetBillingBalance200Response) SetQuotaWindowSeconds(v int32)`

SetQuotaWindowSeconds sets QuotaWindowSeconds field to given value.

### HasQuotaWindowSeconds

`func (o *GetBillingBalance200Response) HasQuotaWindowSeconds() bool`

HasQuotaWindowSeconds returns a boolean if a field has been set.

### GetSource

`func (o *GetBillingBalance200Response) GetSource() string`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *GetBillingBalance200Response) GetSourceOk() (*string, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *GetBillingBalance200Response) SetSource(v string)`

SetSource sets Source field to given value.

### HasSource

`func (o *GetBillingBalance200Response) HasSource() bool`

HasSource returns a boolean if a field has been set.

### GetUnit

`func (o *GetBillingBalance200Response) GetUnit() string`

GetUnit returns the Unit field if non-nil, zero value otherwise.

### GetUnitOk

`func (o *GetBillingBalance200Response) GetUnitOk() (*string, bool)`

GetUnitOk returns a tuple with the Unit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnit

`func (o *GetBillingBalance200Response) SetUnit(v string)`

SetUnit sets Unit field to given value.

### HasUnit

`func (o *GetBillingBalance200Response) HasUnit() bool`

HasUnit returns a boolean if a field has been set.

### GetVisitorQuotaLimit

`func (o *GetBillingBalance200Response) GetVisitorQuotaLimit() int32`

GetVisitorQuotaLimit returns the VisitorQuotaLimit field if non-nil, zero value otherwise.

### GetVisitorQuotaLimitOk

`func (o *GetBillingBalance200Response) GetVisitorQuotaLimitOk() (*int32, bool)`

GetVisitorQuotaLimitOk returns a tuple with the VisitorQuotaLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisitorQuotaLimit

`func (o *GetBillingBalance200Response) SetVisitorQuotaLimit(v int32)`

SetVisitorQuotaLimit sets VisitorQuotaLimit field to given value.

### HasVisitorQuotaLimit

`func (o *GetBillingBalance200Response) HasVisitorQuotaLimit() bool`

HasVisitorQuotaLimit returns a boolean if a field has been set.

### GetVisitorQuotaRemaining

`func (o *GetBillingBalance200Response) GetVisitorQuotaRemaining() int32`

GetVisitorQuotaRemaining returns the VisitorQuotaRemaining field if non-nil, zero value otherwise.

### GetVisitorQuotaRemainingOk

`func (o *GetBillingBalance200Response) GetVisitorQuotaRemainingOk() (*int32, bool)`

GetVisitorQuotaRemainingOk returns a tuple with the VisitorQuotaRemaining field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisitorQuotaRemaining

`func (o *GetBillingBalance200Response) SetVisitorQuotaRemaining(v int32)`

SetVisitorQuotaRemaining sets VisitorQuotaRemaining field to given value.

### HasVisitorQuotaRemaining

`func (o *GetBillingBalance200Response) HasVisitorQuotaRemaining() bool`

HasVisitorQuotaRemaining returns a boolean if a field has been set.

### GetVisitorQuotaResetAt

`func (o *GetBillingBalance200Response) GetVisitorQuotaResetAt() string`

GetVisitorQuotaResetAt returns the VisitorQuotaResetAt field if non-nil, zero value otherwise.

### GetVisitorQuotaResetAtOk

`func (o *GetBillingBalance200Response) GetVisitorQuotaResetAtOk() (*string, bool)`

GetVisitorQuotaResetAtOk returns a tuple with the VisitorQuotaResetAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisitorQuotaResetAt

`func (o *GetBillingBalance200Response) SetVisitorQuotaResetAt(v string)`

SetVisitorQuotaResetAt sets VisitorQuotaResetAt field to given value.

### HasVisitorQuotaResetAt

`func (o *GetBillingBalance200Response) HasVisitorQuotaResetAt() bool`

HasVisitorQuotaResetAt returns a boolean if a field has been set.

### GetVisitorQuotaUsed

`func (o *GetBillingBalance200Response) GetVisitorQuotaUsed() int32`

GetVisitorQuotaUsed returns the VisitorQuotaUsed field if non-nil, zero value otherwise.

### GetVisitorQuotaUsedOk

`func (o *GetBillingBalance200Response) GetVisitorQuotaUsedOk() (*int32, bool)`

GetVisitorQuotaUsedOk returns a tuple with the VisitorQuotaUsed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisitorQuotaUsed

`func (o *GetBillingBalance200Response) SetVisitorQuotaUsed(v int32)`

SetVisitorQuotaUsed sets VisitorQuotaUsed field to given value.

### HasVisitorQuotaUsed

`func (o *GetBillingBalance200Response) HasVisitorQuotaUsed() bool`

HasVisitorQuotaUsed returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


