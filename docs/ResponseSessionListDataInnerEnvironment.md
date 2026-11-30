# ResponseSessionListDataInnerEnvironment

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Generation** | **int64** |  | 
**State** | **string** |  | 
**Layout** | **string** |  | 
**LastError** | **NullableString** |  | 
**LastErrorDetails** | Pointer to [**NullableResponseSessionListDataInnerEnvironmentLastErrorDetails**](ResponseSessionListDataInnerEnvironmentLastErrorDetails.md) |  | [optional] 

## Methods

### NewResponseSessionListDataInnerEnvironment

`func NewResponseSessionListDataInnerEnvironment(generation int64, state string, layout string, lastError NullableString, ) *ResponseSessionListDataInnerEnvironment`

NewResponseSessionListDataInnerEnvironment instantiates a new ResponseSessionListDataInnerEnvironment object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseSessionListDataInnerEnvironmentWithDefaults

`func NewResponseSessionListDataInnerEnvironmentWithDefaults() *ResponseSessionListDataInnerEnvironment`

NewResponseSessionListDataInnerEnvironmentWithDefaults instantiates a new ResponseSessionListDataInnerEnvironment object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetGeneration

`func (o *ResponseSessionListDataInnerEnvironment) GetGeneration() int64`

GetGeneration returns the Generation field if non-nil, zero value otherwise.

### GetGenerationOk

`func (o *ResponseSessionListDataInnerEnvironment) GetGenerationOk() (*int64, bool)`

GetGenerationOk returns a tuple with the Generation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGeneration

`func (o *ResponseSessionListDataInnerEnvironment) SetGeneration(v int64)`

SetGeneration sets Generation field to given value.


### GetState

`func (o *ResponseSessionListDataInnerEnvironment) GetState() string`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *ResponseSessionListDataInnerEnvironment) GetStateOk() (*string, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *ResponseSessionListDataInnerEnvironment) SetState(v string)`

SetState sets State field to given value.


### GetLayout

`func (o *ResponseSessionListDataInnerEnvironment) GetLayout() string`

GetLayout returns the Layout field if non-nil, zero value otherwise.

### GetLayoutOk

`func (o *ResponseSessionListDataInnerEnvironment) GetLayoutOk() (*string, bool)`

GetLayoutOk returns a tuple with the Layout field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLayout

`func (o *ResponseSessionListDataInnerEnvironment) SetLayout(v string)`

SetLayout sets Layout field to given value.


### GetLastError

`func (o *ResponseSessionListDataInnerEnvironment) GetLastError() string`

GetLastError returns the LastError field if non-nil, zero value otherwise.

### GetLastErrorOk

`func (o *ResponseSessionListDataInnerEnvironment) GetLastErrorOk() (*string, bool)`

GetLastErrorOk returns a tuple with the LastError field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastError

`func (o *ResponseSessionListDataInnerEnvironment) SetLastError(v string)`

SetLastError sets LastError field to given value.


### SetLastErrorNil

`func (o *ResponseSessionListDataInnerEnvironment) SetLastErrorNil(b bool)`

 SetLastErrorNil sets the value for LastError to be an explicit nil

### UnsetLastError
`func (o *ResponseSessionListDataInnerEnvironment) UnsetLastError()`

UnsetLastError ensures that no value is present for LastError, not even an explicit nil
### GetLastErrorDetails

`func (o *ResponseSessionListDataInnerEnvironment) GetLastErrorDetails() ResponseSessionListDataInnerEnvironmentLastErrorDetails`

GetLastErrorDetails returns the LastErrorDetails field if non-nil, zero value otherwise.

### GetLastErrorDetailsOk

`func (o *ResponseSessionListDataInnerEnvironment) GetLastErrorDetailsOk() (*ResponseSessionListDataInnerEnvironmentLastErrorDetails, bool)`

GetLastErrorDetailsOk returns a tuple with the LastErrorDetails field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastErrorDetails

`func (o *ResponseSessionListDataInnerEnvironment) SetLastErrorDetails(v ResponseSessionListDataInnerEnvironmentLastErrorDetails)`

SetLastErrorDetails sets LastErrorDetails field to given value.

### HasLastErrorDetails

`func (o *ResponseSessionListDataInnerEnvironment) HasLastErrorDetails() bool`

HasLastErrorDetails returns a boolean if a field has been set.

### SetLastErrorDetailsNil

`func (o *ResponseSessionListDataInnerEnvironment) SetLastErrorDetailsNil(b bool)`

 SetLastErrorDetailsNil sets the value for LastErrorDetails to be an explicit nil

### UnsetLastErrorDetails
`func (o *ResponseSessionListDataInnerEnvironment) UnsetLastErrorDetails()`

UnsetLastErrorDetails ensures that no value is present for LastErrorDetails, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


