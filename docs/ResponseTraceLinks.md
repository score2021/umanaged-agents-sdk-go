# ResponseTraceLinks

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** |  | 
**SessionId** | **string** |  | 
**State** | **string** |  | 
**Note** | Pointer to **string** |  | [optional] 
**Data** | [**[]ResponseTraceLinksDataInner**](ResponseTraceLinksDataInner.md) |  | 

## Methods

### NewResponseTraceLinks

`func NewResponseTraceLinks(type_ string, sessionId string, state string, data []ResponseTraceLinksDataInner, ) *ResponseTraceLinks`

NewResponseTraceLinks instantiates a new ResponseTraceLinks object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseTraceLinksWithDefaults

`func NewResponseTraceLinksWithDefaults() *ResponseTraceLinks`

NewResponseTraceLinksWithDefaults instantiates a new ResponseTraceLinks object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *ResponseTraceLinks) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ResponseTraceLinks) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ResponseTraceLinks) SetType(v string)`

SetType sets Type field to given value.


### GetSessionId

`func (o *ResponseTraceLinks) GetSessionId() string`

GetSessionId returns the SessionId field if non-nil, zero value otherwise.

### GetSessionIdOk

`func (o *ResponseTraceLinks) GetSessionIdOk() (*string, bool)`

GetSessionIdOk returns a tuple with the SessionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSessionId

`func (o *ResponseTraceLinks) SetSessionId(v string)`

SetSessionId sets SessionId field to given value.


### GetState

`func (o *ResponseTraceLinks) GetState() string`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *ResponseTraceLinks) GetStateOk() (*string, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *ResponseTraceLinks) SetState(v string)`

SetState sets State field to given value.


### GetNote

`func (o *ResponseTraceLinks) GetNote() string`

GetNote returns the Note field if non-nil, zero value otherwise.

### GetNoteOk

`func (o *ResponseTraceLinks) GetNoteOk() (*string, bool)`

GetNoteOk returns a tuple with the Note field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNote

`func (o *ResponseTraceLinks) SetNote(v string)`

SetNote sets Note field to given value.

### HasNote

`func (o *ResponseTraceLinks) HasNote() bool`

HasNote returns a boolean if a field has been set.

### GetData

`func (o *ResponseTraceLinks) GetData() []ResponseTraceLinksDataInner`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ResponseTraceLinks) GetDataOk() (*[]ResponseTraceLinksDataInner, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ResponseTraceLinks) SetData(v []ResponseTraceLinksDataInner)`

SetData sets Data field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


