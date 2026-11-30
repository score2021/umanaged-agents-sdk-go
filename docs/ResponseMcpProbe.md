# ResponseMcpProbe

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Url** | **string** |  | 
**Status** | **string** |  | 
**Tools** | [**[]ResponseMcpProbeToolsInner**](ResponseMcpProbeToolsInner.md) |  | 

## Methods

### NewResponseMcpProbe

`func NewResponseMcpProbe(url string, status string, tools []ResponseMcpProbeToolsInner, ) *ResponseMcpProbe`

NewResponseMcpProbe instantiates a new ResponseMcpProbe object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseMcpProbeWithDefaults

`func NewResponseMcpProbeWithDefaults() *ResponseMcpProbe`

NewResponseMcpProbeWithDefaults instantiates a new ResponseMcpProbe object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUrl

`func (o *ResponseMcpProbe) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *ResponseMcpProbe) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *ResponseMcpProbe) SetUrl(v string)`

SetUrl sets Url field to given value.


### GetStatus

`func (o *ResponseMcpProbe) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *ResponseMcpProbe) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *ResponseMcpProbe) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetTools

`func (o *ResponseMcpProbe) GetTools() []ResponseMcpProbeToolsInner`

GetTools returns the Tools field if non-nil, zero value otherwise.

### GetToolsOk

`func (o *ResponseMcpProbe) GetToolsOk() (*[]ResponseMcpProbeToolsInner, bool)`

GetToolsOk returns a tuple with the Tools field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTools

`func (o *ResponseMcpProbe) SetTools(v []ResponseMcpProbeToolsInner)`

SetTools sets Tools field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


