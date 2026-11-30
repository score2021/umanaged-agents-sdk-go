# ResponseGithubImportRepo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Owner** | **string** |  | 
**Repo** | **string** |  | 
**CommitSha** | **string** |  | 

## Methods

### NewResponseGithubImportRepo

`func NewResponseGithubImportRepo(owner string, repo string, commitSha string, ) *ResponseGithubImportRepo`

NewResponseGithubImportRepo instantiates a new ResponseGithubImportRepo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseGithubImportRepoWithDefaults

`func NewResponseGithubImportRepoWithDefaults() *ResponseGithubImportRepo`

NewResponseGithubImportRepoWithDefaults instantiates a new ResponseGithubImportRepo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetOwner

`func (o *ResponseGithubImportRepo) GetOwner() string`

GetOwner returns the Owner field if non-nil, zero value otherwise.

### GetOwnerOk

`func (o *ResponseGithubImportRepo) GetOwnerOk() (*string, bool)`

GetOwnerOk returns a tuple with the Owner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOwner

`func (o *ResponseGithubImportRepo) SetOwner(v string)`

SetOwner sets Owner field to given value.


### GetRepo

`func (o *ResponseGithubImportRepo) GetRepo() string`

GetRepo returns the Repo field if non-nil, zero value otherwise.

### GetRepoOk

`func (o *ResponseGithubImportRepo) GetRepoOk() (*string, bool)`

GetRepoOk returns a tuple with the Repo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRepo

`func (o *ResponseGithubImportRepo) SetRepo(v string)`

SetRepo sets Repo field to given value.


### GetCommitSha

`func (o *ResponseGithubImportRepo) GetCommitSha() string`

GetCommitSha returns the CommitSha field if non-nil, zero value otherwise.

### GetCommitShaOk

`func (o *ResponseGithubImportRepo) GetCommitShaOk() (*string, bool)`

GetCommitShaOk returns a tuple with the CommitSha field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommitSha

`func (o *ResponseGithubImportRepo) SetCommitSha(v string)`

SetCommitSha sets CommitSha field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


