package trustedserviceprograms

import (
	"errors"

	"github.com/nikitakarpei/yacy-rwi-node/companionapp"
	"github.com/nikitakarpei/yacy-rwi-node/trustedappreleases"
)

const (
	Pagerwi    = "pagerwi"
	Pagescrape = "pagescrape"

	branchRef          = "refs/heads/" + companionapp.ReleaseBranch
	githubHostedRunner = "github-hosted"
	publicVisibility   = "public"
)

var (
	ErrOtherRepository   = errors.New("the provenance names another repository")
	ErrOtherOwner        = errors.New("the provenance names another owner")
	ErrOtherBranch       = errors.New("the provenance names another ref than the release branch")
	ErrOtherWorkflow     = errors.New("the provenance names another workflow")
	ErrSelfHostedRunner  = errors.New("the provenance names a runner that GitHub does not host")
	ErrPrivateRepository = errors.New("the provenance names a repository that was not public")
)

type buildWorkflow struct {
	service string
}

func (w buildWorkflow) versionFrom(
	provenance trustedappreleases.Provenance,
) (ProgramVersion, error) {
	if err := w.reasonAgainst(provenance); err != nil {
		return ProgramVersion{}, err
	}

	return ProgramVersion{Commit: provenance.Commit, BuiltAt: provenance.AttestedAt}, nil
}

func (w buildWorkflow) reasonAgainst(provenance trustedappreleases.Provenance) error {
	switch {
	case provenance.RepositoryID != companionapp.RepositoryID:
		return ErrOtherRepository
	case provenance.OwnerID != companionapp.OwnerID:
		return ErrOtherOwner
	case provenance.Ref != branchRef:
		return ErrOtherBranch
	case provenance.WorkflowAddress != provenance.RepositoryAddress+"/"+w.path()+"@"+branchRef:
		return ErrOtherWorkflow
	case provenance.Runner != githubHostedRunner:
		return ErrSelfHostedRunner
	case provenance.Visibility != publicVisibility:
		return ErrPrivateRepository
	default:
		return nil
	}
}

func (w buildWorkflow) path() string {
	return ".github/workflows/build-" + w.service + ".yml"
}
