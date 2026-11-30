# InputUserCustomToolResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** |  | 
**CustomToolUseId** | **string** |  | 
**Content** | [**[]TextContent**](TextContent.md) |  | 
**IsError** | Pointer to **bool** |  | [optional] 

## Methods

### NewInputUserCustomToolResult

`func NewInputUserCustomToolResult(type_ string, customToolUseId string, content []TextContent, ) *InputUserCustomToolResult`

NewInputUserCustomToolResult instantiates a new InputUserCustomToolResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewInputUserCustomToolResultWithDefaults

`func NewInputUserCustomToolResultWithDefaults() *InputUserCustomToolResult`

NewInputUserCustomToolResultWithDefaults instantiates a new InputUserCustomToolResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *InputUserCustomToolResult) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *InputUserCustomToolResult) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *InputUserCustomToolResult) SetType(v string)`

SetType sets Type field to given value.


### GetCustomToolUseId

`func (o *InputUserCustomToolResult) GetCustomToolUseId() string`

GetCustomToolUseId returns the CustomToolUseId field if non-nil, zero value otherwise.

### GetCustomToolUseIdOk

`func (o *InputUserCustomToolResult) GetCustomToolUseIdOk() (*string, bool)`

GetCustomToolUseIdOk returns a tuple with the CustomToolUseId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomToolUseId

`func (o *InputUserCustomToolResult) SetCustomToolUseId(v string)`

SetCustomToolUseId sets CustomToolUseId field to given value.


### GetContent

`func (o *InputUserCustomToolResult) GetContent() []TextContent`

GetContent returns the Content field if non-nil, zero value otherwise.

### GetContentOk

`func (o *InputUserCustomToolResult) GetContentOk() (*[]TextContent, bool)`

GetContentOk returns a tuple with the Content field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContent

`func (o *InputUserCustomToolResult) SetContent(v []TextContent)`

SetContent sets Content field to given value.


### GetIsError

`func (o *InputUserCustomToolResult) GetIsError() bool`

GetIsError returns the IsError field if non-nil, zero value otherwise.

### GetIsErrorOk

`func (o *InputUserCustomToolResult) GetIsErrorOk() (*bool, bool)`

GetIsErrorOk returns a tuple with the IsError field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsError

`func (o *InputUserCustomToolResult) SetIsError(v bool)`

SetIsError sets IsError field to given value.

### HasIsError

`func (o *InputUserCustomToolResult) HasIsError() bool`

HasIsError returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


