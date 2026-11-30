# ResponseGithubScan

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Repo** | [**ResponseGithubScanRepo**](ResponseGithubScanRepo.md) |  | 
**Candidates** | [**[]ResponseGithubScanCandidatesInner**](ResponseGithubScanCandidatesInner.md) |  | 

## Methods

### NewResponseGithubScan

`func NewResponseGithubScan(repo ResponseGithubScanRepo, candidates []ResponseGithubScanCandidatesInner, ) *ResponseGithubScan`

NewResponseGithubScan instantiates a new ResponseGithubScan object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseGithubScanWithDefaults

`func NewResponseGithubScanWithDefaults() *ResponseGithubScan`

NewResponseGithubScanWithDefaults instantiates a new ResponseGithubScan object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRepo

`func (o *ResponseGithubScan) GetRepo() ResponseGithubScanRepo`

GetRepo returns the Repo field if non-nil, zero value otherwise.

### GetRepoOk

`func (o *ResponseGithubScan) GetRepoOk() (*ResponseGithubScanRepo, bool)`

GetRepoOk returns a tuple with the Repo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRepo

`func (o *ResponseGithubScan) SetRepo(v ResponseGithubScanRepo)`

SetRepo sets Repo field to given value.


### GetCandidates

`func (o *ResponseGithubScan) GetCandidates() []ResponseGithubScanCandidatesInner`

GetCandidates returns the Candidates field if non-nil, zero value otherwise.

### GetCandidatesOk

`func (o *ResponseGithubScan) GetCandidatesOk() (*[]ResponseGithubScanCandidatesInner, bool)`

GetCandidatesOk returns a tuple with the Candidates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCandidates

`func (o *ResponseGithubScan) SetCandidates(v []ResponseGithubScanCandidatesInner)`

SetCandidates sets Candidates field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


