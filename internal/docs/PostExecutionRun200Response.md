# PostExecutionRun200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Cached** | Pointer to **bool** | 是否命中执行缓存（当前总是为 false）。 | [optional] 
**CompileMs** | Pointer to **int32** | 编译耗时（毫秒）。解释型语言通常为 0。 | [optional] 
**Error** | Pointer to **string** | 环境层面的简短错误原因。无额外错误时为 null。 | [optional] 
**ExitCode** | Pointer to **int32** | 进程退出码。若进程未正常产生退出码则返回 null。 | [optional] 
**Language** | Pointer to **string** | 执行环境实际使用的语言名称。 | [optional] 
**RunMs** | Pointer to **int32** | 用户程序实际运行的耗时（毫秒）。 | [optional] 
**SecurityMode** | Pointer to **string** | 执行环境的安全策略说明，主要用于诊断回溯。 | [optional] 
**Signal** | Pointer to **int32** | 导致进程终止的信号编号（非信号终止时为 null）。 | [optional] 
**Status** | Pointer to **string** | 用户程序的最终状态。 | [optional] 
**Stderr** | Pointer to **string** | 程序的标准错误或编译器诊断信息。 | [optional] 
**StderrTruncated** | Pointer to **bool** | 标准错误是否因为超出限制被截断。 | [optional] 
**Stdout** | Pointer to **string** | 程序的标准输出。 | [optional] 
**StdoutTruncated** | Pointer to **bool** | 标准输出是否因为超出限制被截断。 | [optional] 
**TimedOut** | Pointer to **bool** | 是否因超过 timeout_ms 限制被终止。 | [optional] 
**TotalMs** | Pointer to **int32** | 执行环境内部调度的总耗时（毫秒）。 | [optional] 

## Methods

### NewPostExecutionRun200Response

`func NewPostExecutionRun200Response() *PostExecutionRun200Response`

NewPostExecutionRun200Response instantiates a new PostExecutionRun200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPostExecutionRun200ResponseWithDefaults

`func NewPostExecutionRun200ResponseWithDefaults() *PostExecutionRun200Response`

NewPostExecutionRun200ResponseWithDefaults instantiates a new PostExecutionRun200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCached

`func (o *PostExecutionRun200Response) GetCached() bool`

GetCached returns the Cached field if non-nil, zero value otherwise.

### GetCachedOk

`func (o *PostExecutionRun200Response) GetCachedOk() (*bool, bool)`

GetCachedOk returns a tuple with the Cached field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCached

`func (o *PostExecutionRun200Response) SetCached(v bool)`

SetCached sets Cached field to given value.

### HasCached

`func (o *PostExecutionRun200Response) HasCached() bool`

HasCached returns a boolean if a field has been set.

### GetCompileMs

`func (o *PostExecutionRun200Response) GetCompileMs() int32`

GetCompileMs returns the CompileMs field if non-nil, zero value otherwise.

### GetCompileMsOk

`func (o *PostExecutionRun200Response) GetCompileMsOk() (*int32, bool)`

GetCompileMsOk returns a tuple with the CompileMs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompileMs

`func (o *PostExecutionRun200Response) SetCompileMs(v int32)`

SetCompileMs sets CompileMs field to given value.

### HasCompileMs

`func (o *PostExecutionRun200Response) HasCompileMs() bool`

HasCompileMs returns a boolean if a field has been set.

### GetError

`func (o *PostExecutionRun200Response) GetError() string`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *PostExecutionRun200Response) GetErrorOk() (*string, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *PostExecutionRun200Response) SetError(v string)`

SetError sets Error field to given value.

### HasError

`func (o *PostExecutionRun200Response) HasError() bool`

HasError returns a boolean if a field has been set.

### GetExitCode

`func (o *PostExecutionRun200Response) GetExitCode() int32`

GetExitCode returns the ExitCode field if non-nil, zero value otherwise.

### GetExitCodeOk

`func (o *PostExecutionRun200Response) GetExitCodeOk() (*int32, bool)`

GetExitCodeOk returns a tuple with the ExitCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExitCode

`func (o *PostExecutionRun200Response) SetExitCode(v int32)`

SetExitCode sets ExitCode field to given value.

### HasExitCode

`func (o *PostExecutionRun200Response) HasExitCode() bool`

HasExitCode returns a boolean if a field has been set.

### GetLanguage

`func (o *PostExecutionRun200Response) GetLanguage() string`

GetLanguage returns the Language field if non-nil, zero value otherwise.

### GetLanguageOk

`func (o *PostExecutionRun200Response) GetLanguageOk() (*string, bool)`

GetLanguageOk returns a tuple with the Language field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanguage

`func (o *PostExecutionRun200Response) SetLanguage(v string)`

SetLanguage sets Language field to given value.

### HasLanguage

`func (o *PostExecutionRun200Response) HasLanguage() bool`

HasLanguage returns a boolean if a field has been set.

### GetRunMs

`func (o *PostExecutionRun200Response) GetRunMs() int32`

GetRunMs returns the RunMs field if non-nil, zero value otherwise.

### GetRunMsOk

`func (o *PostExecutionRun200Response) GetRunMsOk() (*int32, bool)`

GetRunMsOk returns a tuple with the RunMs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRunMs

`func (o *PostExecutionRun200Response) SetRunMs(v int32)`

SetRunMs sets RunMs field to given value.

### HasRunMs

`func (o *PostExecutionRun200Response) HasRunMs() bool`

HasRunMs returns a boolean if a field has been set.

### GetSecurityMode

`func (o *PostExecutionRun200Response) GetSecurityMode() string`

GetSecurityMode returns the SecurityMode field if non-nil, zero value otherwise.

### GetSecurityModeOk

`func (o *PostExecutionRun200Response) GetSecurityModeOk() (*string, bool)`

GetSecurityModeOk returns a tuple with the SecurityMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecurityMode

`func (o *PostExecutionRun200Response) SetSecurityMode(v string)`

SetSecurityMode sets SecurityMode field to given value.

### HasSecurityMode

`func (o *PostExecutionRun200Response) HasSecurityMode() bool`

HasSecurityMode returns a boolean if a field has been set.

### GetSignal

`func (o *PostExecutionRun200Response) GetSignal() int32`

GetSignal returns the Signal field if non-nil, zero value otherwise.

### GetSignalOk

`func (o *PostExecutionRun200Response) GetSignalOk() (*int32, bool)`

GetSignalOk returns a tuple with the Signal field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignal

`func (o *PostExecutionRun200Response) SetSignal(v int32)`

SetSignal sets Signal field to given value.

### HasSignal

`func (o *PostExecutionRun200Response) HasSignal() bool`

HasSignal returns a boolean if a field has been set.

### GetStatus

`func (o *PostExecutionRun200Response) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *PostExecutionRun200Response) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *PostExecutionRun200Response) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *PostExecutionRun200Response) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetStderr

`func (o *PostExecutionRun200Response) GetStderr() string`

GetStderr returns the Stderr field if non-nil, zero value otherwise.

### GetStderrOk

`func (o *PostExecutionRun200Response) GetStderrOk() (*string, bool)`

GetStderrOk returns a tuple with the Stderr field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStderr

`func (o *PostExecutionRun200Response) SetStderr(v string)`

SetStderr sets Stderr field to given value.

### HasStderr

`func (o *PostExecutionRun200Response) HasStderr() bool`

HasStderr returns a boolean if a field has been set.

### GetStderrTruncated

`func (o *PostExecutionRun200Response) GetStderrTruncated() bool`

GetStderrTruncated returns the StderrTruncated field if non-nil, zero value otherwise.

### GetStderrTruncatedOk

`func (o *PostExecutionRun200Response) GetStderrTruncatedOk() (*bool, bool)`

GetStderrTruncatedOk returns a tuple with the StderrTruncated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStderrTruncated

`func (o *PostExecutionRun200Response) SetStderrTruncated(v bool)`

SetStderrTruncated sets StderrTruncated field to given value.

### HasStderrTruncated

`func (o *PostExecutionRun200Response) HasStderrTruncated() bool`

HasStderrTruncated returns a boolean if a field has been set.

### GetStdout

`func (o *PostExecutionRun200Response) GetStdout() string`

GetStdout returns the Stdout field if non-nil, zero value otherwise.

### GetStdoutOk

`func (o *PostExecutionRun200Response) GetStdoutOk() (*string, bool)`

GetStdoutOk returns a tuple with the Stdout field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStdout

`func (o *PostExecutionRun200Response) SetStdout(v string)`

SetStdout sets Stdout field to given value.

### HasStdout

`func (o *PostExecutionRun200Response) HasStdout() bool`

HasStdout returns a boolean if a field has been set.

### GetStdoutTruncated

`func (o *PostExecutionRun200Response) GetStdoutTruncated() bool`

GetStdoutTruncated returns the StdoutTruncated field if non-nil, zero value otherwise.

### GetStdoutTruncatedOk

`func (o *PostExecutionRun200Response) GetStdoutTruncatedOk() (*bool, bool)`

GetStdoutTruncatedOk returns a tuple with the StdoutTruncated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStdoutTruncated

`func (o *PostExecutionRun200Response) SetStdoutTruncated(v bool)`

SetStdoutTruncated sets StdoutTruncated field to given value.

### HasStdoutTruncated

`func (o *PostExecutionRun200Response) HasStdoutTruncated() bool`

HasStdoutTruncated returns a boolean if a field has been set.

### GetTimedOut

`func (o *PostExecutionRun200Response) GetTimedOut() bool`

GetTimedOut returns the TimedOut field if non-nil, zero value otherwise.

### GetTimedOutOk

`func (o *PostExecutionRun200Response) GetTimedOutOk() (*bool, bool)`

GetTimedOutOk returns a tuple with the TimedOut field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimedOut

`func (o *PostExecutionRun200Response) SetTimedOut(v bool)`

SetTimedOut sets TimedOut field to given value.

### HasTimedOut

`func (o *PostExecutionRun200Response) HasTimedOut() bool`

HasTimedOut returns a boolean if a field has been set.

### GetTotalMs

`func (o *PostExecutionRun200Response) GetTotalMs() int32`

GetTotalMs returns the TotalMs field if non-nil, zero value otherwise.

### GetTotalMsOk

`func (o *PostExecutionRun200Response) GetTotalMsOk() (*int32, bool)`

GetTotalMsOk returns a tuple with the TotalMs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalMs

`func (o *PostExecutionRun200Response) SetTotalMs(v int32)`

SetTotalMs sets TotalMs field to given value.

### HasTotalMs

`func (o *PostExecutionRun200Response) HasTotalMs() bool`

HasTotalMs returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


