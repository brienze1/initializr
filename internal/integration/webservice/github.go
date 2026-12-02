package webservice

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/brienze1/initializr/internal/domain/entity"
	"github.com/brienze1/initializr/internal/infra/properties"
	"github.com/brienze1/initializr/internal/integration/adapter"
	"github.com/brienze1/initializr/internal/integration/webservice/dto"
	"github.com/brienze1/initializr/pkg/errs"
	"github.com/brienze1/initializr/pkg/logger"
)

const (
	gitHubApiVersion = "2022-11-28"
	gitHubAccept     = "application/vnd.github+json"
	userAgent        = "initializr"
	cleanupField     = "remoteCleanup"
)

type gitHubWebservice struct {
	client *http.Client
}

func NewGitHubWebservice(client *http.Client) adapter.GitHubWebservice {
	return &gitHubWebservice{client: client}
}

func (g *gitHubWebservice) Find(ctx context.Context) (entity.Account, error) {
	logger.Debug(ctx, "Started")

	if properties.Properties().GitHub.Token == "" {
		return entity.Account{}, errs.BadRequestError("set GH_TOKEN or GITHUB_TOKEN to create a GitHub repository", "INIT-41400", gitHubDetail("token missing"))
	}
	response, err := g.send(ctx, http.MethodGet, "/user", nil)
	if err != nil {
		return entity.Account{}, errs.RemoteError(err, "failed to reach the GitHub API", "INIT-41502", gitHubDetail("unreachable"))
	}
	defer response.Body.Close()

	switch response.StatusCode {
	case http.StatusOK:
	case http.StatusUnauthorized:
		return entity.Account{}, rejectedTokenError("INIT-40502")
	default:
		return entity.Account{}, unexpectedStatusError(response, "GitHub failed to identify the token's user", "INIT-41502")
	}
	var account dto.Account
	if err := json.NewDecoder(response.Body).Decode(&account); err != nil {
		return entity.Account{}, errs.RemoteError(err, "GitHub answered with an unreadable user", "INIT-46502", gitHubDetail("unreadable answer"))
	}

	logger.Debug(ctx, "Finished", account)
	return account.ToEntity(), nil
}

func (g *gitHubWebservice) EnsureAvailable(ctx context.Context, repository entity.RepositoryName) error {
	logger.Debug(ctx, "Started", repository)

	response, err := g.send(ctx, http.MethodGet, "/repos/"+repository.Value, nil)
	if err != nil {
		return errs.RemoteError(err, "failed to reach the GitHub API", "INIT-42502", gitHubDetail("unreachable"))
	}
	defer response.Body.Close()

	switch response.StatusCode {
	case http.StatusNotFound:
	case http.StatusOK:
		return errs.ConflictError("repository "+repository.Value+" already exists on GitHub", "INIT-41409", gitHubDetail("already exists"))
	case http.StatusUnauthorized:
		return rejectedTokenError("INIT-40502")
	default:
		return unexpectedStatusError(response, "GitHub failed to check whether "+repository.Value+" exists", "INIT-42502")
	}

	logger.Debug(ctx, "Finished", repository)
	return nil
}

func (g *gitHubWebservice) Create(ctx context.Context, publication entity.PublicationRequest, account entity.Account) (entity.RemoteRepository, error) {
	logger.Debug(ctx, "Started", publication, account)

	body, err := json.Marshal(dto.NewCreateRepositoryRequest(publication))
	if err != nil {
		return entity.RemoteRepository{}, errs.InternalServerError(err, "INIT-41500", "failed to encode the repository request")
	}
	response, err := g.send(ctx, http.MethodPost, createPath(publication.Repository, account), body)
	if err != nil {
		return entity.RemoteRepository{}, errs.RemoteError(err, "failed to reach the GitHub API", "INIT-43502", gitHubDetail("unreachable"))
	}
	defer response.Body.Close()

	switch response.StatusCode {
	case http.StatusCreated:
	case http.StatusUnauthorized:
		return entity.RemoteRepository{}, rejectedTokenError("INIT-40502")
	case http.StatusUnprocessableEntity:
		if errorResponse := readErrorResponse(response); errorResponse.IsNameTaken() {
			return entity.RemoteRepository{}, errs.ConflictError("repository "+publication.Repository.Value+" already exists on GitHub", "INIT-42409", gitHubDetail("already exists"))
		}
		return entity.RemoteRepository{}, errs.RemoteError(errors.New(response.Status), "GitHub refused to create "+publication.Repository.Value, "INIT-43502", gitHubDetail("create refused"))
	case http.StatusForbidden:
		return entity.RemoteRepository{}, errs.RemoteError(errors.New(response.Status), "the token may not create repositories for "+publication.Repository.Owner()+" (needs the repo scope or the Administration write permission)", "INIT-43502", gitHubDetail("create forbidden"))
	case http.StatusNotFound:
		return entity.RemoteRepository{}, errs.RemoteError(errors.New(response.Status), "organization "+publication.Repository.Owner()+" not found or not accessible", "INIT-43502", gitHubDetail("owner not found"))
	default:
		return entity.RemoteRepository{}, unexpectedStatusError(response, "GitHub failed to create "+publication.Repository.Value, "INIT-43502")
	}
	var repository dto.Repository
	if err := json.NewDecoder(response.Body).Decode(&repository); err != nil {
		return entity.RemoteRepository{}, errs.RemoteError(err, "GitHub answered with an unreadable repository", "INIT-47502", gitHubDetail("unreadable answer"))
	}
	remote := repository.ToEntity()

	logger.Debug(ctx, "Finished", remote)
	return remote, nil
}

func (g *gitHubWebservice) Delete(ctx context.Context, repository entity.RemoteRepository, cause error) error {
	logger.Debug(ctx, "Started", repository)

	cleanup := errs.ErrorDetails{Attribute: cleanupField, Messages: []string{"deleted " + repository.FullName}}
	response, err := g.send(ctx, http.MethodDelete, "/repos/"+repository.FullName, nil)
	if err == nil {
		defer response.Body.Close()
	}
	if err != nil || response.StatusCode != http.StatusNoContent {
		cleanup.Messages = []string{"failed: delete " + repository.FullName + " by hand"}
	}

	logger.Debug(ctx, "Finished", repository, cleanup)
	return errs.WithDetails(errs.AsBaseError(cause, "INIT-42500", "unexpected failure before the remote cleanup"), cleanup)
}

func (g *gitHubWebservice) send(ctx context.Context, method, path string, body []byte) (*http.Response, error) {
	github := properties.Properties().GitHub
	request, err := http.NewRequestWithContext(ctx, method, github.ApiURL+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Authorization", "Bearer "+github.Token)
	request.Header.Set("Accept", gitHubAccept)
	request.Header.Set("X-GitHub-Api-Version", gitHubApiVersion)
	request.Header.Set("User-Agent", userAgent)
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	return g.client.Do(request)
}

func createPath(repository entity.RepositoryName, account entity.Account) string {
	if repository.IsOwnedBy(account) {
		return "/user/repos"
	}
	return "/orgs/" + repository.Owner() + "/repos"
}

func readErrorResponse(response *http.Response) dto.ErrorResponse {
	var errorResponse dto.ErrorResponse
	_ = json.NewDecoder(response.Body).Decode(&errorResponse)
	return errorResponse
}

func rejectedTokenError(code string) errs.BaseError {
	return errs.RemoteError(errors.New(strconv.Itoa(http.StatusUnauthorized)), "GitHub rejected the token in GH_TOKEN or GITHUB_TOKEN", code, gitHubDetail("token rejected"))
}

func unexpectedStatusError(response *http.Response, description, code string) errs.BaseError {
	message := response.Status
	if errorResponse := readErrorResponse(response); errorResponse.Message != "" {
		message += ": " + errorResponse.Message
	}
	return errs.RemoteError(errors.New(message), description+" ("+message+")", code, gitHubDetail("unexpected answer"))
}

func gitHubDetail(message string) errs.ErrorDetails {
	return errs.ErrorDetails{Attribute: entity.FieldGitHub, Messages: []string{message}}
}
