# ResponseGithubImport

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Repo** | [**ResponseGithubImportRepo**](ResponseGithubImportRepo.md) |  | 
**Results** | [**[]ResponseGithubImportResultsInner**](ResponseGithubImportResultsInner.md) |  | 

## Methods

### NewResponseGithubImport

`func NewResponseGithubImport(repo ResponseGithubImportRepo, results []ResponseGithubImportResultsInner, ) *ResponseGithubImport`

NewResponseGithubImport instantiates a new ResponseGithubImport object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseGithubImportWithDefaults

`func NewResponseGithubImportWithDefaults() *ResponseGithubImport`

NewResponseGithubImportWithDefaults instantiates a new ResponseGithubImport object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRepo

`func (o *ResponseGithubImport) GetRepo() ResponseGithubImportRepo`

GetRepo returns the Repo field if non-nil, zero value otherwise.

### GetRepoOk

`func (o *ResponseGithubImport) GetRepoOk() (*ResponseGithubImportRepo, bool)`

GetRepoOk returns a tuple with the Repo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRepo

`func (o *ResponseGithubImport) SetRepo(v ResponseGithubImportRepo)`

SetRepo sets Repo field to given value.


### GetResults

`func (o *ResponseGithubImport) GetResults() []ResponseGithubImportResultsInner`

GetResults returns the Results field if non-nil, zero value otherwise.

### GetResultsOk

`func (o *ResponseGithubImport) GetResultsOk() (*[]ResponseGithubImportResultsInner, bool)`

GetResultsOk returns a tuple with the Results field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResults

`func (o *ResponseGithubImport) SetResults(v []ResponseGithubImportResultsInner)`

SetResults sets Results field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


