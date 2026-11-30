# InputUserMessage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** |  | 
**Content** | [**[]TextContent**](TextContent.md) |  | 

## Methods

### NewInputUserMessage

`func NewInputUserMessage(type_ string, content []TextContent, ) *InputUserMessage`

NewInputUserMessage instantiates a new InputUserMessage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewInputUserMessageWithDefaults

`func NewInputUserMessageWithDefaults() *InputUserMessage`

NewInputUserMessageWithDefaults instantiates a new InputUserMessage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *InputUserMessage) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *InputUserMessage) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *InputUserMessage) SetType(v string)`

SetType sets Type field to given value.


### GetContent

`func (o *InputUserMessage) GetContent() []TextContent`

GetContent returns the Content field if non-nil, zero value otherwise.

### GetContentOk

`func (o *InputUserMessage) GetContentOk() (*[]TextContent, bool)`

GetContentOk returns a tuple with the Content field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContent

`func (o *InputUserMessage) SetContent(v []TextContent)`

SetContent sets Content field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


