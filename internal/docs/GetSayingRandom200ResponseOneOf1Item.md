# GetSayingRandom200ResponseOneOf1Item

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Author** | Pointer to **string** | 作者或说话者。 | [optional] 
**Authorinfo** | Pointer to [**GetSayingRandom200ResponseOneOfAuthorinfo**](GetSayingRandom200ResponseOneOfAuthorinfo.md) |  | [optional] 
**Category** | Pointer to **string** | 语录分类。 | [optional] 
**Content** | Pointer to **string** | 语录正文。 | [optional] 
**ContentLength** | Pointer to **int32** | 正文字数。 | [optional] 
**Corpus** | Pointer to **string** | 所属语料库标识。 | [optional] 
**CreatedAt** | Pointer to **string** | 语料入库时间戳（秒），部分语料返回。 | [optional] 
**MatchedTags** | Pointer to **[]string** | 命中的标签，部分模式返回。 | [optional] 
**Source** | Pointer to **string** | 语录出处或来源。 | [optional] 
**Uuid** | Pointer to **string** | 语录唯一标识。 | [optional] 

## Methods

### NewGetSayingRandom200ResponseOneOf1Item

`func NewGetSayingRandom200ResponseOneOf1Item() *GetSayingRandom200ResponseOneOf1Item`

NewGetSayingRandom200ResponseOneOf1Item instantiates a new GetSayingRandom200ResponseOneOf1Item object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetSayingRandom200ResponseOneOf1ItemWithDefaults

`func NewGetSayingRandom200ResponseOneOf1ItemWithDefaults() *GetSayingRandom200ResponseOneOf1Item`

NewGetSayingRandom200ResponseOneOf1ItemWithDefaults instantiates a new GetSayingRandom200ResponseOneOf1Item object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthor

`func (o *GetSayingRandom200ResponseOneOf1Item) GetAuthor() string`

GetAuthor returns the Author field if non-nil, zero value otherwise.

### GetAuthorOk

`func (o *GetSayingRandom200ResponseOneOf1Item) GetAuthorOk() (*string, bool)`

GetAuthorOk returns a tuple with the Author field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthor

`func (o *GetSayingRandom200ResponseOneOf1Item) SetAuthor(v string)`

SetAuthor sets Author field to given value.

### HasAuthor

`func (o *GetSayingRandom200ResponseOneOf1Item) HasAuthor() bool`

HasAuthor returns a boolean if a field has been set.

### GetAuthorinfo

`func (o *GetSayingRandom200ResponseOneOf1Item) GetAuthorinfo() GetSayingRandom200ResponseOneOfAuthorinfo`

GetAuthorinfo returns the Authorinfo field if non-nil, zero value otherwise.

### GetAuthorinfoOk

`func (o *GetSayingRandom200ResponseOneOf1Item) GetAuthorinfoOk() (*GetSayingRandom200ResponseOneOfAuthorinfo, bool)`

GetAuthorinfoOk returns a tuple with the Authorinfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthorinfo

`func (o *GetSayingRandom200ResponseOneOf1Item) SetAuthorinfo(v GetSayingRandom200ResponseOneOfAuthorinfo)`

SetAuthorinfo sets Authorinfo field to given value.

### HasAuthorinfo

`func (o *GetSayingRandom200ResponseOneOf1Item) HasAuthorinfo() bool`

HasAuthorinfo returns a boolean if a field has been set.

### GetCategory

`func (o *GetSayingRandom200ResponseOneOf1Item) GetCategory() string`

GetCategory returns the Category field if non-nil, zero value otherwise.

### GetCategoryOk

`func (o *GetSayingRandom200ResponseOneOf1Item) GetCategoryOk() (*string, bool)`

GetCategoryOk returns a tuple with the Category field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCategory

`func (o *GetSayingRandom200ResponseOneOf1Item) SetCategory(v string)`

SetCategory sets Category field to given value.

### HasCategory

`func (o *GetSayingRandom200ResponseOneOf1Item) HasCategory() bool`

HasCategory returns a boolean if a field has been set.

### GetContent

`func (o *GetSayingRandom200ResponseOneOf1Item) GetContent() string`

GetContent returns the Content field if non-nil, zero value otherwise.

### GetContentOk

`func (o *GetSayingRandom200ResponseOneOf1Item) GetContentOk() (*string, bool)`

GetContentOk returns a tuple with the Content field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContent

`func (o *GetSayingRandom200ResponseOneOf1Item) SetContent(v string)`

SetContent sets Content field to given value.

### HasContent

`func (o *GetSayingRandom200ResponseOneOf1Item) HasContent() bool`

HasContent returns a boolean if a field has been set.

### GetContentLength

`func (o *GetSayingRandom200ResponseOneOf1Item) GetContentLength() int32`

GetContentLength returns the ContentLength field if non-nil, zero value otherwise.

### GetContentLengthOk

`func (o *GetSayingRandom200ResponseOneOf1Item) GetContentLengthOk() (*int32, bool)`

GetContentLengthOk returns a tuple with the ContentLength field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContentLength

`func (o *GetSayingRandom200ResponseOneOf1Item) SetContentLength(v int32)`

SetContentLength sets ContentLength field to given value.

### HasContentLength

`func (o *GetSayingRandom200ResponseOneOf1Item) HasContentLength() bool`

HasContentLength returns a boolean if a field has been set.

### GetCorpus

`func (o *GetSayingRandom200ResponseOneOf1Item) GetCorpus() string`

GetCorpus returns the Corpus field if non-nil, zero value otherwise.

### GetCorpusOk

`func (o *GetSayingRandom200ResponseOneOf1Item) GetCorpusOk() (*string, bool)`

GetCorpusOk returns a tuple with the Corpus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCorpus

`func (o *GetSayingRandom200ResponseOneOf1Item) SetCorpus(v string)`

SetCorpus sets Corpus field to given value.

### HasCorpus

`func (o *GetSayingRandom200ResponseOneOf1Item) HasCorpus() bool`

HasCorpus returns a boolean if a field has been set.

### GetCreatedAt

`func (o *GetSayingRandom200ResponseOneOf1Item) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *GetSayingRandom200ResponseOneOf1Item) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *GetSayingRandom200ResponseOneOf1Item) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *GetSayingRandom200ResponseOneOf1Item) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetMatchedTags

`func (o *GetSayingRandom200ResponseOneOf1Item) GetMatchedTags() []string`

GetMatchedTags returns the MatchedTags field if non-nil, zero value otherwise.

### GetMatchedTagsOk

`func (o *GetSayingRandom200ResponseOneOf1Item) GetMatchedTagsOk() (*[]string, bool)`

GetMatchedTagsOk returns a tuple with the MatchedTags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMatchedTags

`func (o *GetSayingRandom200ResponseOneOf1Item) SetMatchedTags(v []string)`

SetMatchedTags sets MatchedTags field to given value.

### HasMatchedTags

`func (o *GetSayingRandom200ResponseOneOf1Item) HasMatchedTags() bool`

HasMatchedTags returns a boolean if a field has been set.

### GetSource

`func (o *GetSayingRandom200ResponseOneOf1Item) GetSource() string`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *GetSayingRandom200ResponseOneOf1Item) GetSourceOk() (*string, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *GetSayingRandom200ResponseOneOf1Item) SetSource(v string)`

SetSource sets Source field to given value.

### HasSource

`func (o *GetSayingRandom200ResponseOneOf1Item) HasSource() bool`

HasSource returns a boolean if a field has been set.

### GetUuid

`func (o *GetSayingRandom200ResponseOneOf1Item) GetUuid() string`

GetUuid returns the Uuid field if non-nil, zero value otherwise.

### GetUuidOk

`func (o *GetSayingRandom200ResponseOneOf1Item) GetUuidOk() (*string, bool)`

GetUuidOk returns a tuple with the Uuid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUuid

`func (o *GetSayingRandom200ResponseOneOf1Item) SetUuid(v string)`

SetUuid sets Uuid field to given value.

### HasUuid

`func (o *GetSayingRandom200ResponseOneOf1Item) HasUuid() bool`

HasUuid returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


