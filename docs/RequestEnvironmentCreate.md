# RequestEnvironmentCreate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** |  | 
**BaseEnvironmentId** | **string** |  | 
**InitScript** | Pointer to **string** |  | [optional] [default to ""]
**ArtifactExport** | Pointer to [**RequestEnvironmentCreateArtifactExport**](RequestEnvironmentCreateArtifactExport.md) |  | [optional] 
**Config** | Pointer to [**RequestEnvironmentCreateConfig**](RequestEnvironmentCreateConfig.md) |  | [optional] 

## Methods

### NewRequestEnvironmentCreate

`func NewRequestEnvironmentCreate(name string, baseEnvironmentId string, ) *RequestEnvironmentCreate`

NewRequestEnvironmentCreate instantiates a new RequestEnvironmentCreate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRequestEnvironmentCreateWithDefaults

`func NewRequestEnvironmentCreateWithDefaults() *RequestEnvironmentCreate`

NewRequestEnvironmentCreateWithDefaults instantiates a new RequestEnvironmentCreate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *RequestEnvironmentCreate) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *RequestEnvironmentCreate) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *RequestEnvironmentCreate) SetName(v string)`

SetName sets Name field to given value.


### GetBaseEnvironmentId

`func (o *RequestEnvironmentCreate) GetBaseEnvironmentId() string`

GetBaseEnvironmentId returns the BaseEnvironmentId field if non-nil, zero value otherwise.

### GetBaseEnvironmentIdOk

`func (o *RequestEnvironmentCreate) GetBaseEnvironmentIdOk() (*string, bool)`

GetBaseEnvironmentIdOk returns a tuple with the BaseEnvironmentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBaseEnvironmentId

`func (o *RequestEnvironmentCreate) SetBaseEnvironmentId(v string)`

SetBaseEnvironmentId sets BaseEnvironmentId field to given value.


### GetInitScript

`func (o *RequestEnvironmentCreate) GetInitScript() string`

GetInitScript returns the InitScript field if non-nil, zero value otherwise.

### GetInitScriptOk

`func (o *RequestEnvironmentCreate) GetInitScriptOk() (*string, bool)`

GetInitScriptOk returns a tuple with the InitScript field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInitScript

`func (o *RequestEnvironmentCreate) SetInitScript(v string)`

SetInitScript sets InitScript field to given value.

### HasInitScript

`func (o *RequestEnvironmentCreate) HasInitScript() bool`

HasInitScript returns a boolean if a field has been set.

### GetArtifactExport

`func (o *RequestEnvironmentCreate) GetArtifactExport() RequestEnvironmentCreateArtifactExport`

GetArtifactExport returns the ArtifactExport field if non-nil, zero value otherwise.

### GetArtifactExportOk

`func (o *RequestEnvironmentCreate) GetArtifactExportOk() (*RequestEnvironmentCreateArtifactExport, bool)`

GetArtifactExportOk returns a tuple with the ArtifactExport field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArtifactExport

`func (o *RequestEnvironmentCreate) SetArtifactExport(v RequestEnvironmentCreateArtifactExport)`

SetArtifactExport sets ArtifactExport field to given value.

### HasArtifactExport

`func (o *RequestEnvironmentCreate) HasArtifactExport() bool`

HasArtifactExport returns a boolean if a field has been set.

### GetConfig

`func (o *RequestEnvironmentCreate) GetConfig() RequestEnvironmentCreateConfig`

GetConfig returns the Config field if non-nil, zero value otherwise.

### GetConfigOk

`func (o *RequestEnvironmentCreate) GetConfigOk() (*RequestEnvironmentCreateConfig, bool)`

GetConfigOk returns a tuple with the Config field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfig

`func (o *RequestEnvironmentCreate) SetConfig(v RequestEnvironmentCreateConfig)`

SetConfig sets Config field to given value.

### HasConfig

`func (o *RequestEnvironmentCreate) HasConfig() bool`

HasConfig returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


