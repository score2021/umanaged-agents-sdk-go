# ResponseTraceLinksDataInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**InputEventId** | **string** |  | 
**TraceId** | **string** |  | 
**State** | **string** |  | 
**Exported** | **int64** |  | 
**Verified** | **int64** |  | 
**Pending** | **int64** |  | 
**Failed** | **int64** |  | 
**Unknown** | **int64** |  | 
**Drifted** | **int64** |  | 
**DuplicatesSeen** | **int64** |  | 
**Url** | **NullableString** |  | 

## Methods

### NewResponseTraceLinksDataInner

`func NewResponseTraceLinksDataInner(inputEventId string, traceId string, state string, exported int64, verified int64, pending int64, failed int64, unknown int64, drifted int64, duplicatesSeen int64, url NullableString, ) *ResponseTraceLinksDataInner`

NewResponseTraceLinksDataInner instantiates a new ResponseTraceLinksDataInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseTraceLinksDataInnerWithDefaults

`func NewResponseTraceLinksDataInnerWithDefaults() *ResponseTraceLinksDataInner`

NewResponseTraceLinksDataInnerWithDefaults instantiates a new ResponseTraceLinksDataInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetInputEventId

`func (o *ResponseTraceLinksDataInner) GetInputEventId() string`

GetInputEventId returns the InputEventId field if non-nil, zero value otherwise.

### GetInputEventIdOk

`func (o *ResponseTraceLinksDataInner) GetInputEventIdOk() (*string, bool)`

GetInputEventIdOk returns a tuple with the InputEventId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputEventId

`func (o *ResponseTraceLinksDataInner) SetInputEventId(v string)`

SetInputEventId sets InputEventId field to given value.


### GetTraceId

`func (o *ResponseTraceLinksDataInner) GetTraceId() string`

GetTraceId returns the TraceId field if non-nil, zero value otherwise.

### GetTraceIdOk

`func (o *ResponseTraceLinksDataInner) GetTraceIdOk() (*string, bool)`

GetTraceIdOk returns a tuple with the TraceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTraceId

`func (o *ResponseTraceLinksDataInner) SetTraceId(v string)`

SetTraceId sets TraceId field to given value.


### GetState

`func (o *ResponseTraceLinksDataInner) GetState() string`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *ResponseTraceLinksDataInner) GetStateOk() (*string, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *ResponseTraceLinksDataInner) SetState(v string)`

SetState sets State field to given value.


### GetExported

`func (o *ResponseTraceLinksDataInner) GetExported() int64`

GetExported returns the Exported field if non-nil, zero value otherwise.

### GetExportedOk

`func (o *ResponseTraceLinksDataInner) GetExportedOk() (*int64, bool)`

GetExportedOk returns a tuple with the Exported field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExported

`func (o *ResponseTraceLinksDataInner) SetExported(v int64)`

SetExported sets Exported field to given value.


### GetVerified

`func (o *ResponseTraceLinksDataInner) GetVerified() int64`

GetVerified returns the Verified field if non-nil, zero value otherwise.

### GetVerifiedOk

`func (o *ResponseTraceLinksDataInner) GetVerifiedOk() (*int64, bool)`

GetVerifiedOk returns a tuple with the Verified field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerified

`func (o *ResponseTraceLinksDataInner) SetVerified(v int64)`

SetVerified sets Verified field to given value.


### GetPending

`func (o *ResponseTraceLinksDataInner) GetPending() int64`

GetPending returns the Pending field if non-nil, zero value otherwise.

### GetPendingOk

`func (o *ResponseTraceLinksDataInner) GetPendingOk() (*int64, bool)`

GetPendingOk returns a tuple with the Pending field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPending

`func (o *ResponseTraceLinksDataInner) SetPending(v int64)`

SetPending sets Pending field to given value.


### GetFailed

`func (o *ResponseTraceLinksDataInner) GetFailed() int64`

GetFailed returns the Failed field if non-nil, zero value otherwise.

### GetFailedOk

`func (o *ResponseTraceLinksDataInner) GetFailedOk() (*int64, bool)`

GetFailedOk returns a tuple with the Failed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFailed

`func (o *ResponseTraceLinksDataInner) SetFailed(v int64)`

SetFailed sets Failed field to given value.


### GetUnknown

`func (o *ResponseTraceLinksDataInner) GetUnknown() int64`

GetUnknown returns the Unknown field if non-nil, zero value otherwise.

### GetUnknownOk

`func (o *ResponseTraceLinksDataInner) GetUnknownOk() (*int64, bool)`

GetUnknownOk returns a tuple with the Unknown field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnknown

`func (o *ResponseTraceLinksDataInner) SetUnknown(v int64)`

SetUnknown sets Unknown field to given value.


### GetDrifted

`func (o *ResponseTraceLinksDataInner) GetDrifted() int64`

GetDrifted returns the Drifted field if non-nil, zero value otherwise.

### GetDriftedOk

`func (o *ResponseTraceLinksDataInner) GetDriftedOk() (*int64, bool)`

GetDriftedOk returns a tuple with the Drifted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDrifted

`func (o *ResponseTraceLinksDataInner) SetDrifted(v int64)`

SetDrifted sets Drifted field to given value.


### GetDuplicatesSeen

`func (o *ResponseTraceLinksDataInner) GetDuplicatesSeen() int64`

GetDuplicatesSeen returns the DuplicatesSeen field if non-nil, zero value otherwise.

### GetDuplicatesSeenOk

`func (o *ResponseTraceLinksDataInner) GetDuplicatesSeenOk() (*int64, bool)`

GetDuplicatesSeenOk returns a tuple with the DuplicatesSeen field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuplicatesSeen

`func (o *ResponseTraceLinksDataInner) SetDuplicatesSeen(v int64)`

SetDuplicatesSeen sets DuplicatesSeen field to given value.


### GetUrl

`func (o *ResponseTraceLinksDataInner) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *ResponseTraceLinksDataInner) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *ResponseTraceLinksDataInner) SetUrl(v string)`

SetUrl sets Url field to given value.


### SetUrlNil

`func (o *ResponseTraceLinksDataInner) SetUrlNil(b bool)`

 SetUrlNil sets the value for Url to be an explicit nil

### UnsetUrl
`func (o *ResponseTraceLinksDataInner) UnsetUrl()`

UnsetUrl ensures that no value is present for Url, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


