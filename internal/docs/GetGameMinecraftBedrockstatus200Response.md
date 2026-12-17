# GetGameMinecraftBedrockstatus200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Edition** | Pointer to **string** | 服务端类型标识，MCPE 代表基岩版，MCEE 代表教育版。 | [optional] 
**Gamemode** | Pointer to **string** | 服务器的默认游戏模式。 | [optional] 
**Ip** | Pointer to **string** | 服务器域名解析后的 IP 地址。 | [optional] 
**LatencyMs** | Pointer to **int32** | 云端接口服务器到目标服务器的网络测速耗时（毫秒）。 | [optional] 
**MaxPlayers** | Pointer to **int32** | 服务器配置的最大玩家容量（大型服务器常伪造此数值以显示热度）。 | [optional] 
**MotdClean** | Pointer to **string** | 第一行 MOTD 的纯文本格式。 | [optional] 
**MotdHtml** | Pointer to **string** | 第一行 MOTD 的 HTML 渲染格式，内置的颜色码已被转为内联样式，可直接在前端渲染展示。 | [optional] 
**Online** | Pointer to **bool** | 服务器当前是否在线。为 false 时其余字段均不会被返回。 | [optional] 
**Players** | Pointer to **int32** | 当前在线的玩家数量。 | [optional] 
**Port** | Pointer to **int32** | 实际查询的基岩版端口。 | [optional] 
**PortV4** | Pointer to **int32** | 服务端广播的 IPv4 端口（部分服务器可能不返回此字段）。 | [optional] 
**PortV6** | Pointer to **int32** | 服务端广播的 IPv6 端口（部分服务器可能不返回此字段）。 | [optional] 
**Protocol** | Pointer to **int32** | 基岩版底层的网络协议版本号。 | [optional] 
**ServerGuid** | Pointer to **string** | 服务端唯一的 GUID（以字符串格式返回，防止 JavaScript 大整数精度丢失）。 | [optional] 
**SubMotdClean** | Pointer to **string** | 第二行 MOTD 的纯文本格式。 | [optional] 
**SubMotdHtml** | Pointer to **string** | 基岩版特有的第二行 MOTD 的 HTML 渲染格式（部分服务器此字段可能为空）。 | [optional] 
**Version** | Pointer to **string** | 服务端上报的版本字符串。注意：部分服务器可能会将此字段修改为任意的广告文本。 | [optional] 

## Methods

### NewGetGameMinecraftBedrockstatus200Response

`func NewGetGameMinecraftBedrockstatus200Response() *GetGameMinecraftBedrockstatus200Response`

NewGetGameMinecraftBedrockstatus200Response instantiates a new GetGameMinecraftBedrockstatus200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetGameMinecraftBedrockstatus200ResponseWithDefaults

`func NewGetGameMinecraftBedrockstatus200ResponseWithDefaults() *GetGameMinecraftBedrockstatus200Response`

NewGetGameMinecraftBedrockstatus200ResponseWithDefaults instantiates a new GetGameMinecraftBedrockstatus200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEdition

`func (o *GetGameMinecraftBedrockstatus200Response) GetEdition() string`

GetEdition returns the Edition field if non-nil, zero value otherwise.

### GetEditionOk

`func (o *GetGameMinecraftBedrockstatus200Response) GetEditionOk() (*string, bool)`

GetEditionOk returns a tuple with the Edition field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEdition

`func (o *GetGameMinecraftBedrockstatus200Response) SetEdition(v string)`

SetEdition sets Edition field to given value.

### HasEdition

`func (o *GetGameMinecraftBedrockstatus200Response) HasEdition() bool`

HasEdition returns a boolean if a field has been set.

### GetGamemode

`func (o *GetGameMinecraftBedrockstatus200Response) GetGamemode() string`

GetGamemode returns the Gamemode field if non-nil, zero value otherwise.

### GetGamemodeOk

`func (o *GetGameMinecraftBedrockstatus200Response) GetGamemodeOk() (*string, bool)`

GetGamemodeOk returns a tuple with the Gamemode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGamemode

`func (o *GetGameMinecraftBedrockstatus200Response) SetGamemode(v string)`

SetGamemode sets Gamemode field to given value.

### HasGamemode

`func (o *GetGameMinecraftBedrockstatus200Response) HasGamemode() bool`

HasGamemode returns a boolean if a field has been set.

### GetIp

`func (o *GetGameMinecraftBedrockstatus200Response) GetIp() string`

GetIp returns the Ip field if non-nil, zero value otherwise.

### GetIpOk

`func (o *GetGameMinecraftBedrockstatus200Response) GetIpOk() (*string, bool)`

GetIpOk returns a tuple with the Ip field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIp

`func (o *GetGameMinecraftBedrockstatus200Response) SetIp(v string)`

SetIp sets Ip field to given value.

### HasIp

`func (o *GetGameMinecraftBedrockstatus200Response) HasIp() bool`

HasIp returns a boolean if a field has been set.

### GetLatencyMs

`func (o *GetGameMinecraftBedrockstatus200Response) GetLatencyMs() int32`

GetLatencyMs returns the LatencyMs field if non-nil, zero value otherwise.

### GetLatencyMsOk

`func (o *GetGameMinecraftBedrockstatus200Response) GetLatencyMsOk() (*int32, bool)`

GetLatencyMsOk returns a tuple with the LatencyMs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLatencyMs

`func (o *GetGameMinecraftBedrockstatus200Response) SetLatencyMs(v int32)`

SetLatencyMs sets LatencyMs field to given value.

### HasLatencyMs

`func (o *GetGameMinecraftBedrockstatus200Response) HasLatencyMs() bool`

HasLatencyMs returns a boolean if a field has been set.

### GetMaxPlayers

`func (o *GetGameMinecraftBedrockstatus200Response) GetMaxPlayers() int32`

GetMaxPlayers returns the MaxPlayers field if non-nil, zero value otherwise.

### GetMaxPlayersOk

`func (o *GetGameMinecraftBedrockstatus200Response) GetMaxPlayersOk() (*int32, bool)`

GetMaxPlayersOk returns a tuple with the MaxPlayers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxPlayers

`func (o *GetGameMinecraftBedrockstatus200Response) SetMaxPlayers(v int32)`

SetMaxPlayers sets MaxPlayers field to given value.

### HasMaxPlayers

`func (o *GetGameMinecraftBedrockstatus200Response) HasMaxPlayers() bool`

HasMaxPlayers returns a boolean if a field has been set.

### GetMotdClean

`func (o *GetGameMinecraftBedrockstatus200Response) GetMotdClean() string`

GetMotdClean returns the MotdClean field if non-nil, zero value otherwise.

### GetMotdCleanOk

`func (o *GetGameMinecraftBedrockstatus200Response) GetMotdCleanOk() (*string, bool)`

GetMotdCleanOk returns a tuple with the MotdClean field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMotdClean

`func (o *GetGameMinecraftBedrockstatus200Response) SetMotdClean(v string)`

SetMotdClean sets MotdClean field to given value.

### HasMotdClean

`func (o *GetGameMinecraftBedrockstatus200Response) HasMotdClean() bool`

HasMotdClean returns a boolean if a field has been set.

### GetMotdHtml

`func (o *GetGameMinecraftBedrockstatus200Response) GetMotdHtml() string`

GetMotdHtml returns the MotdHtml field if non-nil, zero value otherwise.

### GetMotdHtmlOk

`func (o *GetGameMinecraftBedrockstatus200Response) GetMotdHtmlOk() (*string, bool)`

GetMotdHtmlOk returns a tuple with the MotdHtml field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMotdHtml

`func (o *GetGameMinecraftBedrockstatus200Response) SetMotdHtml(v string)`

SetMotdHtml sets MotdHtml field to given value.

### HasMotdHtml

`func (o *GetGameMinecraftBedrockstatus200Response) HasMotdHtml() bool`

HasMotdHtml returns a boolean if a field has been set.

### GetOnline

`func (o *GetGameMinecraftBedrockstatus200Response) GetOnline() bool`

GetOnline returns the Online field if non-nil, zero value otherwise.

### GetOnlineOk

`func (o *GetGameMinecraftBedrockstatus200Response) GetOnlineOk() (*bool, bool)`

GetOnlineOk returns a tuple with the Online field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOnline

`func (o *GetGameMinecraftBedrockstatus200Response) SetOnline(v bool)`

SetOnline sets Online field to given value.

### HasOnline

`func (o *GetGameMinecraftBedrockstatus200Response) HasOnline() bool`

HasOnline returns a boolean if a field has been set.

### GetPlayers

`func (o *GetGameMinecraftBedrockstatus200Response) GetPlayers() int32`

GetPlayers returns the Players field if non-nil, zero value otherwise.

### GetPlayersOk

`func (o *GetGameMinecraftBedrockstatus200Response) GetPlayersOk() (*int32, bool)`

GetPlayersOk returns a tuple with the Players field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlayers

`func (o *GetGameMinecraftBedrockstatus200Response) SetPlayers(v int32)`

SetPlayers sets Players field to given value.

### HasPlayers

`func (o *GetGameMinecraftBedrockstatus200Response) HasPlayers() bool`

HasPlayers returns a boolean if a field has been set.

### GetPort

`func (o *GetGameMinecraftBedrockstatus200Response) GetPort() int32`

GetPort returns the Port field if non-nil, zero value otherwise.

### GetPortOk

`func (o *GetGameMinecraftBedrockstatus200Response) GetPortOk() (*int32, bool)`

GetPortOk returns a tuple with the Port field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPort

`func (o *GetGameMinecraftBedrockstatus200Response) SetPort(v int32)`

SetPort sets Port field to given value.

### HasPort

`func (o *GetGameMinecraftBedrockstatus200Response) HasPort() bool`

HasPort returns a boolean if a field has been set.

### GetPortV4

`func (o *GetGameMinecraftBedrockstatus200Response) GetPortV4() int32`

GetPortV4 returns the PortV4 field if non-nil, zero value otherwise.

### GetPortV4Ok

`func (o *GetGameMinecraftBedrockstatus200Response) GetPortV4Ok() (*int32, bool)`

GetPortV4Ok returns a tuple with the PortV4 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPortV4

`func (o *GetGameMinecraftBedrockstatus200Response) SetPortV4(v int32)`

SetPortV4 sets PortV4 field to given value.

### HasPortV4

`func (o *GetGameMinecraftBedrockstatus200Response) HasPortV4() bool`

HasPortV4 returns a boolean if a field has been set.

### GetPortV6

`func (o *GetGameMinecraftBedrockstatus200Response) GetPortV6() int32`

GetPortV6 returns the PortV6 field if non-nil, zero value otherwise.

### GetPortV6Ok

`func (o *GetGameMinecraftBedrockstatus200Response) GetPortV6Ok() (*int32, bool)`

GetPortV6Ok returns a tuple with the PortV6 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPortV6

`func (o *GetGameMinecraftBedrockstatus200Response) SetPortV6(v int32)`

SetPortV6 sets PortV6 field to given value.

### HasPortV6

`func (o *GetGameMinecraftBedrockstatus200Response) HasPortV6() bool`

HasPortV6 returns a boolean if a field has been set.

### GetProtocol

`func (o *GetGameMinecraftBedrockstatus200Response) GetProtocol() int32`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *GetGameMinecraftBedrockstatus200Response) GetProtocolOk() (*int32, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *GetGameMinecraftBedrockstatus200Response) SetProtocol(v int32)`

SetProtocol sets Protocol field to given value.

### HasProtocol

`func (o *GetGameMinecraftBedrockstatus200Response) HasProtocol() bool`

HasProtocol returns a boolean if a field has been set.

### GetServerGuid

`func (o *GetGameMinecraftBedrockstatus200Response) GetServerGuid() string`

GetServerGuid returns the ServerGuid field if non-nil, zero value otherwise.

### GetServerGuidOk

`func (o *GetGameMinecraftBedrockstatus200Response) GetServerGuidOk() (*string, bool)`

GetServerGuidOk returns a tuple with the ServerGuid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServerGuid

`func (o *GetGameMinecraftBedrockstatus200Response) SetServerGuid(v string)`

SetServerGuid sets ServerGuid field to given value.

### HasServerGuid

`func (o *GetGameMinecraftBedrockstatus200Response) HasServerGuid() bool`

HasServerGuid returns a boolean if a field has been set.

### GetSubMotdClean

`func (o *GetGameMinecraftBedrockstatus200Response) GetSubMotdClean() string`

GetSubMotdClean returns the SubMotdClean field if non-nil, zero value otherwise.

### GetSubMotdCleanOk

`func (o *GetGameMinecraftBedrockstatus200Response) GetSubMotdCleanOk() (*string, bool)`

GetSubMotdCleanOk returns a tuple with the SubMotdClean field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubMotdClean

`func (o *GetGameMinecraftBedrockstatus200Response) SetSubMotdClean(v string)`

SetSubMotdClean sets SubMotdClean field to given value.

### HasSubMotdClean

`func (o *GetGameMinecraftBedrockstatus200Response) HasSubMotdClean() bool`

HasSubMotdClean returns a boolean if a field has been set.

### GetSubMotdHtml

`func (o *GetGameMinecraftBedrockstatus200Response) GetSubMotdHtml() string`

GetSubMotdHtml returns the SubMotdHtml field if non-nil, zero value otherwise.

### GetSubMotdHtmlOk

`func (o *GetGameMinecraftBedrockstatus200Response) GetSubMotdHtmlOk() (*string, bool)`

GetSubMotdHtmlOk returns a tuple with the SubMotdHtml field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubMotdHtml

`func (o *GetGameMinecraftBedrockstatus200Response) SetSubMotdHtml(v string)`

SetSubMotdHtml sets SubMotdHtml field to given value.

### HasSubMotdHtml

`func (o *GetGameMinecraftBedrockstatus200Response) HasSubMotdHtml() bool`

HasSubMotdHtml returns a boolean if a field has been set.

### GetVersion

`func (o *GetGameMinecraftBedrockstatus200Response) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *GetGameMinecraftBedrockstatus200Response) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *GetGameMinecraftBedrockstatus200Response) SetVersion(v string)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *GetGameMinecraftBedrockstatus200Response) HasVersion() bool`

HasVersion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


