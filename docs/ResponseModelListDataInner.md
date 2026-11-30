# ResponseModelListDataInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**DisplayName** | **string** |  | 
**ContextWindow** | Pointer to **int64** |  | [optional] 
**MaxOutputTokens** | Pointer to **int64** |  | [optional] 
**Provider** | Pointer to **NullableString** |  | [optional] 
**InputModalities** | Pointer to **[]string** |  | [optional] 
**OutputModalities** | Pointer to **[]string** |  | [optional] 
**AgentTypes** | Pointer to **[]string** |  | [optional] 
**ToolCall** | Pointer to **string** |  | [optional] 
**Available** | Pointer to **bool** |  | [optional] 
**UnavailableReason** | Pointer to **string** |  | [optional] 
**Pricing** | Pointer to [**[]ResponseModelListDataInnerPricingInner**](ResponseModelListDataInnerPricingInner.md) |  | [optional] 

## Methods

### NewResponseModelListDataInner

`func NewResponseModelListDataInner(id string, displayName string, ) *ResponseModelListDataInner`

NewResponseModelListDataInner instantiates a new ResponseModelListDataInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseModelListDataInnerWithDefaults

`func NewResponseModelListDataInnerWithDefaults() *ResponseModelListDataInner`

NewResponseModelListDataInnerWithDefaults instantiates a new ResponseModelListDataInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ResponseModelListDataInner) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ResponseModelListDataInner) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ResponseModelListDataInner) SetId(v string)`

SetId sets Id field to given value.


### GetDisplayName

`func (o *ResponseModelListDataInner) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *ResponseModelListDataInner) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *ResponseModelListDataInner) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.


### GetContextWindow

`func (o *ResponseModelListDataInner) GetContextWindow() int64`

GetContextWindow returns the ContextWindow field if non-nil, zero value otherwise.

### GetContextWindowOk

`func (o *ResponseModelListDataInner) GetContextWindowOk() (*int64, bool)`

GetContextWindowOk returns a tuple with the ContextWindow field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContextWindow

`func (o *ResponseModelListDataInner) SetContextWindow(v int64)`

SetContextWindow sets ContextWindow field to given value.

### HasContextWindow

`func (o *ResponseModelListDataInner) HasContextWindow() bool`

HasContextWindow returns a boolean if a field has been set.

### GetMaxOutputTokens

`func (o *ResponseModelListDataInner) GetMaxOutputTokens() int64`

GetMaxOutputTokens returns the MaxOutputTokens field if non-nil, zero value otherwise.

### GetMaxOutputTokensOk

`func (o *ResponseModelListDataInner) GetMaxOutputTokensOk() (*int64, bool)`

GetMaxOutputTokensOk returns a tuple with the MaxOutputTokens field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxOutputTokens

`func (o *ResponseModelListDataInner) SetMaxOutputTokens(v int64)`

SetMaxOutputTokens sets MaxOutputTokens field to given value.

### HasMaxOutputTokens

`func (o *ResponseModelListDataInner) HasMaxOutputTokens() bool`

HasMaxOutputTokens returns a boolean if a field has been set.

### GetProvider

`func (o *ResponseModelListDataInner) GetProvider() string`

GetProvider returns the Provider field if non-nil, zero value otherwise.

### GetProviderOk

`func (o *ResponseModelListDataInner) GetProviderOk() (*string, bool)`

GetProviderOk returns a tuple with the Provider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProvider

`func (o *ResponseModelListDataInner) SetProvider(v string)`

SetProvider sets Provider field to given value.

### HasProvider

`func (o *ResponseModelListDataInner) HasProvider() bool`

HasProvider returns a boolean if a field has been set.

### SetProviderNil

`func (o *ResponseModelListDataInner) SetProviderNil(b bool)`

 SetProviderNil sets the value for Provider to be an explicit nil

### UnsetProvider
`func (o *ResponseModelListDataInner) UnsetProvider()`

UnsetProvider ensures that no value is present for Provider, not even an explicit nil
### GetInputModalities

`func (o *ResponseModelListDataInner) GetInputModalities() []string`

GetInputModalities returns the InputModalities field if non-nil, zero value otherwise.

### GetInputModalitiesOk

`func (o *ResponseModelListDataInner) GetInputModalitiesOk() (*[]string, bool)`

GetInputModalitiesOk returns a tuple with the InputModalities field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputModalities

`func (o *ResponseModelListDataInner) SetInputModalities(v []string)`

SetInputModalities sets InputModalities field to given value.

### HasInputModalities

`func (o *ResponseModelListDataInner) HasInputModalities() bool`

HasInputModalities returns a boolean if a field has been set.

### GetOutputModalities

`func (o *ResponseModelListDataInner) GetOutputModalities() []string`

GetOutputModalities returns the OutputModalities field if non-nil, zero value otherwise.

### GetOutputModalitiesOk

`func (o *ResponseModelListDataInner) GetOutputModalitiesOk() (*[]string, bool)`

GetOutputModalitiesOk returns a tuple with the OutputModalities field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOutputModalities

`func (o *ResponseModelListDataInner) SetOutputModalities(v []string)`

SetOutputModalities sets OutputModalities field to given value.

### HasOutputModalities

`func (o *ResponseModelListDataInner) HasOutputModalities() bool`

HasOutputModalities returns a boolean if a field has been set.

### GetAgentTypes

`func (o *ResponseModelListDataInner) GetAgentTypes() []string`

GetAgentTypes returns the AgentTypes field if non-nil, zero value otherwise.

### GetAgentTypesOk

`func (o *ResponseModelListDataInner) GetAgentTypesOk() (*[]string, bool)`

GetAgentTypesOk returns a tuple with the AgentTypes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentTypes

`func (o *ResponseModelListDataInner) SetAgentTypes(v []string)`

SetAgentTypes sets AgentTypes field to given value.

### HasAgentTypes

`func (o *ResponseModelListDataInner) HasAgentTypes() bool`

HasAgentTypes returns a boolean if a field has been set.

### GetToolCall

`func (o *ResponseModelListDataInner) GetToolCall() string`

GetToolCall returns the ToolCall field if non-nil, zero value otherwise.

### GetToolCallOk

`func (o *ResponseModelListDataInner) GetToolCallOk() (*string, bool)`

GetToolCallOk returns a tuple with the ToolCall field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetToolCall

`func (o *ResponseModelListDataInner) SetToolCall(v string)`

SetToolCall sets ToolCall field to given value.

### HasToolCall

`func (o *ResponseModelListDataInner) HasToolCall() bool`

HasToolCall returns a boolean if a field has been set.

### GetAvailable

`func (o *ResponseModelListDataInner) GetAvailable() bool`

GetAvailable returns the Available field if non-nil, zero value otherwise.

### GetAvailableOk

`func (o *ResponseModelListDataInner) GetAvailableOk() (*bool, bool)`

GetAvailableOk returns a tuple with the Available field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvailable

`func (o *ResponseModelListDataInner) SetAvailable(v bool)`

SetAvailable sets Available field to given value.

### HasAvailable

`func (o *ResponseModelListDataInner) HasAvailable() bool`

HasAvailable returns a boolean if a field has been set.

### GetUnavailableReason

`func (o *ResponseModelListDataInner) GetUnavailableReason() string`

GetUnavailableReason returns the UnavailableReason field if non-nil, zero value otherwise.

### GetUnavailableReasonOk

`func (o *ResponseModelListDataInner) GetUnavailableReasonOk() (*string, bool)`

GetUnavailableReasonOk returns a tuple with the UnavailableReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnavailableReason

`func (o *ResponseModelListDataInner) SetUnavailableReason(v string)`

SetUnavailableReason sets UnavailableReason field to given value.

### HasUnavailableReason

`func (o *ResponseModelListDataInner) HasUnavailableReason() bool`

HasUnavailableReason returns a boolean if a field has been set.

### GetPricing

`func (o *ResponseModelListDataInner) GetPricing() []ResponseModelListDataInnerPricingInner`

GetPricing returns the Pricing field if non-nil, zero value otherwise.

### GetPricingOk

`func (o *ResponseModelListDataInner) GetPricingOk() (*[]ResponseModelListDataInnerPricingInner, bool)`

GetPricingOk returns a tuple with the Pricing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPricing

`func (o *ResponseModelListDataInner) SetPricing(v []ResponseModelListDataInnerPricingInner)`

SetPricing sets Pricing field to given value.

### HasPricing

`func (o *ResponseModelListDataInner) HasPricing() bool`

HasPricing returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


