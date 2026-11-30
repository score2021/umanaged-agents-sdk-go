# ResponseSession

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**Type** | **string** |  | 
**Status** | **string** |  | 
**StopReason** | [**NullableResponseSessionListDataInnerStopReason**](ResponseSessionListDataInnerStopReason.md) |  | 
**Agent** | [**ResponseSessionListDataInnerAgent**](ResponseSessionListDataInnerAgent.md) |  | 
**EnvironmentId** | **string** |  | 
**Title** | **NullableString** |  | 
**Resources** | [**[]ResponseSessionListDataInnerResourcesInner**](ResponseSessionListDataInnerResourcesInner.md) |  | 
**VaultIds** | **[]string** |  | 
**CreatedBy** | **string** |  | 
**CreatedAt** | **string** |  | 
**UpdatedAt** | **string** |  | 
**ExpiresAt** | **NullableString** |  | 
**ArchivedAt** | **NullableString** |  | 
**ArchivedBy** | **NullableString** |  | 
**Environment** | Pointer to [**ResponseSessionListDataInnerEnvironment**](ResponseSessionListDataInnerEnvironment.md) |  | [optional] 

## Methods

### NewResponseSession

`func NewResponseSession(id string, type_ string, status string, stopReason NullableResponseSessionListDataInnerStopReason, agent ResponseSessionListDataInnerAgent, environmentId string, title NullableString, resources []ResponseSessionListDataInnerResourcesInner, vaultIds []string, createdBy string, createdAt string, updatedAt string, expiresAt NullableString, archivedAt NullableString, archivedBy NullableString, ) *ResponseSession`

NewResponseSession instantiates a new ResponseSession object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseSessionWithDefaults

`func NewResponseSessionWithDefaults() *ResponseSession`

NewResponseSessionWithDefaults instantiates a new ResponseSession object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ResponseSession) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ResponseSession) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ResponseSession) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *ResponseSession) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ResponseSession) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ResponseSession) SetType(v string)`

SetType sets Type field to given value.


### GetStatus

`func (o *ResponseSession) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *ResponseSession) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *ResponseSession) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetStopReason

`func (o *ResponseSession) GetStopReason() ResponseSessionListDataInnerStopReason`

GetStopReason returns the StopReason field if non-nil, zero value otherwise.

### GetStopReasonOk

`func (o *ResponseSession) GetStopReasonOk() (*ResponseSessionListDataInnerStopReason, bool)`

GetStopReasonOk returns a tuple with the StopReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStopReason

`func (o *ResponseSession) SetStopReason(v ResponseSessionListDataInnerStopReason)`

SetStopReason sets StopReason field to given value.


### SetStopReasonNil

`func (o *ResponseSession) SetStopReasonNil(b bool)`

 SetStopReasonNil sets the value for StopReason to be an explicit nil

### UnsetStopReason
`func (o *ResponseSession) UnsetStopReason()`

UnsetStopReason ensures that no value is present for StopReason, not even an explicit nil
### GetAgent

`func (o *ResponseSession) GetAgent() ResponseSessionListDataInnerAgent`

GetAgent returns the Agent field if non-nil, zero value otherwise.

### GetAgentOk

`func (o *ResponseSession) GetAgentOk() (*ResponseSessionListDataInnerAgent, bool)`

GetAgentOk returns a tuple with the Agent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgent

`func (o *ResponseSession) SetAgent(v ResponseSessionListDataInnerAgent)`

SetAgent sets Agent field to given value.


### GetEnvironmentId

`func (o *ResponseSession) GetEnvironmentId() string`

GetEnvironmentId returns the EnvironmentId field if non-nil, zero value otherwise.

### GetEnvironmentIdOk

`func (o *ResponseSession) GetEnvironmentIdOk() (*string, bool)`

GetEnvironmentIdOk returns a tuple with the EnvironmentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnvironmentId

`func (o *ResponseSession) SetEnvironmentId(v string)`

SetEnvironmentId sets EnvironmentId field to given value.


### GetTitle

`func (o *ResponseSession) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *ResponseSession) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *ResponseSession) SetTitle(v string)`

SetTitle sets Title field to given value.


### SetTitleNil

`func (o *ResponseSession) SetTitleNil(b bool)`

 SetTitleNil sets the value for Title to be an explicit nil

### UnsetTitle
`func (o *ResponseSession) UnsetTitle()`

UnsetTitle ensures that no value is present for Title, not even an explicit nil
### GetResources

`func (o *ResponseSession) GetResources() []ResponseSessionListDataInnerResourcesInner`

GetResources returns the Resources field if non-nil, zero value otherwise.

### GetResourcesOk

`func (o *ResponseSession) GetResourcesOk() (*[]ResponseSessionListDataInnerResourcesInner, bool)`

GetResourcesOk returns a tuple with the Resources field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResources

`func (o *ResponseSession) SetResources(v []ResponseSessionListDataInnerResourcesInner)`

SetResources sets Resources field to given value.


### GetVaultIds

`func (o *ResponseSession) GetVaultIds() []string`

GetVaultIds returns the VaultIds field if non-nil, zero value otherwise.

### GetVaultIdsOk

`func (o *ResponseSession) GetVaultIdsOk() (*[]string, bool)`

GetVaultIdsOk returns a tuple with the VaultIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVaultIds

`func (o *ResponseSession) SetVaultIds(v []string)`

SetVaultIds sets VaultIds field to given value.


### GetCreatedBy

`func (o *ResponseSession) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *ResponseSession) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *ResponseSession) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.


### GetCreatedAt

`func (o *ResponseSession) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *ResponseSession) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *ResponseSession) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.


### GetUpdatedAt

`func (o *ResponseSession) GetUpdatedAt() string`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *ResponseSession) GetUpdatedAtOk() (*string, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *ResponseSession) SetUpdatedAt(v string)`

SetUpdatedAt sets UpdatedAt field to given value.


### GetExpiresAt

`func (o *ResponseSession) GetExpiresAt() string`

GetExpiresAt returns the ExpiresAt field if non-nil, zero value otherwise.

### GetExpiresAtOk

`func (o *ResponseSession) GetExpiresAtOk() (*string, bool)`

GetExpiresAtOk returns a tuple with the ExpiresAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresAt

`func (o *ResponseSession) SetExpiresAt(v string)`

SetExpiresAt sets ExpiresAt field to given value.


### SetExpiresAtNil

`func (o *ResponseSession) SetExpiresAtNil(b bool)`

 SetExpiresAtNil sets the value for ExpiresAt to be an explicit nil

### UnsetExpiresAt
`func (o *ResponseSession) UnsetExpiresAt()`

UnsetExpiresAt ensures that no value is present for ExpiresAt, not even an explicit nil
### GetArchivedAt

`func (o *ResponseSession) GetArchivedAt() string`

GetArchivedAt returns the ArchivedAt field if non-nil, zero value otherwise.

### GetArchivedAtOk

`func (o *ResponseSession) GetArchivedAtOk() (*string, bool)`

GetArchivedAtOk returns a tuple with the ArchivedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArchivedAt

`func (o *ResponseSession) SetArchivedAt(v string)`

SetArchivedAt sets ArchivedAt field to given value.


### SetArchivedAtNil

`func (o *ResponseSession) SetArchivedAtNil(b bool)`

 SetArchivedAtNil sets the value for ArchivedAt to be an explicit nil

### UnsetArchivedAt
`func (o *ResponseSession) UnsetArchivedAt()`

UnsetArchivedAt ensures that no value is present for ArchivedAt, not even an explicit nil
### GetArchivedBy

`func (o *ResponseSession) GetArchivedBy() string`

GetArchivedBy returns the ArchivedBy field if non-nil, zero value otherwise.

### GetArchivedByOk

`func (o *ResponseSession) GetArchivedByOk() (*string, bool)`

GetArchivedByOk returns a tuple with the ArchivedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArchivedBy

`func (o *ResponseSession) SetArchivedBy(v string)`

SetArchivedBy sets ArchivedBy field to given value.


### SetArchivedByNil

`func (o *ResponseSession) SetArchivedByNil(b bool)`

 SetArchivedByNil sets the value for ArchivedBy to be an explicit nil

### UnsetArchivedBy
`func (o *ResponseSession) UnsetArchivedBy()`

UnsetArchivedBy ensures that no value is present for ArchivedBy, not even an explicit nil
### GetEnvironment

`func (o *ResponseSession) GetEnvironment() ResponseSessionListDataInnerEnvironment`

GetEnvironment returns the Environment field if non-nil, zero value otherwise.

### GetEnvironmentOk

`func (o *ResponseSession) GetEnvironmentOk() (*ResponseSessionListDataInnerEnvironment, bool)`

GetEnvironmentOk returns a tuple with the Environment field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnvironment

`func (o *ResponseSession) SetEnvironment(v ResponseSessionListDataInnerEnvironment)`

SetEnvironment sets Environment field to given value.

### HasEnvironment

`func (o *ResponseSession) HasEnvironment() bool`

HasEnvironment returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


