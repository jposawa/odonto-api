package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jposawa/odonto-api/internal/access"
	"github.com/jposawa/odonto-api/internal/postgres/db"
)

// Access implementa access.Repository.
type Access struct {
	queries *db.Queries
}

// Não executa nada: faz o compilador avisar aqui se a interface mudar.
var _ access.Repository = (*Access)(nil)

func NewAccess(pool *pgxpool.Pool) *Access {
	return &Access{queries: db.New(pool)}
}

func (a *Access) FindUser(ctx context.Context, authUID string) (access.User, error) {
	row, err := a.queries.GetUserByAuthUID(ctx, text(authUID))
	return toUser(row, err, access.ErrUserNotFound)
}

func (a *Access) LinkInvitedUser(ctx context.Context, identity access.Identity) (access.User, error) {
	row, err := a.queries.LinkInvitedUser(ctx, db.LinkInvitedUserParams{
		AuthUid: text(identity.UID), Name: identity.Name, Email: identity.Email,
	})
	return toUser(row, err, access.ErrUserNotFound)
}

func (a *Access) CreateUser(ctx context.Context, identity access.Identity) (access.User, error) {
	row, err := a.queries.CreateUser(ctx, db.CreateUserParams{
		AuthUid: text(identity.UID), Name: identity.Name, Email: identity.Email,
	})
	return toUser(row, err, access.ErrEmailInUse)
}

func (a *Access) ListMemberships(ctx context.Context, userID string) ([]access.Membership, error) {
	rows, err := a.queries.ListMemberships(ctx, userID)
	if err != nil {
		return nil, err
	}
	memberships := make([]access.Membership, len(rows))
	for i, row := range rows {
		memberships[i] = access.Membership{
			ClinicID: row.ClinicID, ClinicName: row.ClinicName, Permissions: toPermissions(row.Permissions),
		}
	}
	return memberships, nil
}

func (a *Access) ListMembers(ctx context.Context, clinicID string) ([]access.Member, error) {
	rows, err := a.queries.ListMembers(ctx, clinicID)
	if err != nil {
		return nil, err
	}
	members := make([]access.Member, len(rows))
	for i, row := range rows {
		members[i] = access.Member{
			ID: row.ID, Name: row.Name, Email: row.Email, Roles: row.Roles, Permissions: toPermissions(row.Permissions),
		}
	}
	return members, nil
}

// toUser traduz a linha e o erro do banco para a regra. whenEmpty é o que significa, em cada
// consulta, não voltar nenhuma linha.
func toUser(row db.User, err, whenEmpty error) (access.User, error) {
	if errors.Is(err, pgx.ErrNoRows) {
		return access.User{}, whenEmpty
	}
	if err != nil {
		return access.User{}, err
	}
	return access.User{ID: row.ID, Name: row.Name, Email: row.Email, IsDisabled: row.DisabledAt.Valid}, nil
}

func toPermissions(keys []string) access.Permissions {
	permissions := make(access.Permissions, len(keys))
	for i, key := range keys {
		permissions[i] = access.Permission(key)
	}
	return permissions
}

func text(value string) pgtype.Text {
	return pgtype.Text{String: value, Valid: true}
}
