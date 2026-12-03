# Organizations

`github.com/ownlabs-dev/sesam/v2/plugins/organization` groups people into organizations: members with roles, invitations by e-mail, teams, organizations inside organizations (tenants of tenants), and the organization a session currently works in. Roles grant permissions, which the plugin checks for its own actions and the app can ask about for its own.

```go
org := organization.New(organization.Options{
	InvitationURL: func(token string) string { return "https://app.example.com/invite?token=" + token },
})
auth, err := sesam.New(sesam.Config{…, SendEmail: send, Plugins: []sesam.Plugin{pw, org}})
```

Whoever creates an organization becomes its member with the role `owner`. Every organization keeps at least one owner: the last one cannot leave, be removed or lose the role (`409 last_owner`).

## Roles and permissions

A permission is an action on a resource, e.g. `"project": {"create"}`. A role grants a set of them; a member can have several roles. The default roles (`organization.DefaultRoles()`):

| Resource | Actions | owner | admin | member |
|---|---|---|---|---|
| `organization` | `create` (organizations inside it), `update`, `delete` | all | `create`, `update` | – |
| `member` | `create` (add directly), `update` (change roles), `delete` | all | all | – |
| `invitation` | `create`, `cancel` | all | all | – |
| `team` | `create`, `update` (rename, members), `delete` | all | all | – |

Every member sees the organization, its members, teams and the organizations inside it.

**Nobody can hand out more than they have.** To give, take or change a role, or to remove a member, the acting person needs every permission of the roles involved. So an admin cannot make someone owner, nor remove or demote an owner.

Add the app's own resources by extending the defaults, then ask before the app's own actions:

```go
roles := organization.DefaultRoles()
roles[organization.RoleOwner]["project"] = []string{"create", "delete"}
roles[organization.RoleAdmin]["project"] = []string{"create"}
roles["billing"] = organization.Permissions{"invoice": {"read"}}
org := organization.New(organization.Options{Roles: roles})

ok, err := org.HasPermission(ctx, userID, orgID, organization.Permissions{"project": {"delete"}})
```

Or, with the active organization of the request (see below): `act, _ := org.Active(ctx, session)` and `org.RolesHave(act.Roles, need)`. Pages ask `POST /organization/has-permission`.

## Organizations inside organizations

`CreateOrganization` with `ParentID` (needs `organization:create` in the parent) creates an organization inside another one, up to `MaxDepth` levels. A member of an organization has the same roles in every organization below it, without being listed as their member: `Roles` and `HasPermission` combine the roles along the way up. An organization that still contains others cannot be deleted (`409 organization_has_children`); delete from the bottom up.

## Invitations

`POST /organization/invite {email, roles?, team_id?}` (needs `invitation:create` and every permission of the roles) creates an invitation for seven days and, with `InvitationURL` and `Config.SendEmail`, sends an e-mail with a one-time link. The token is only in the e-mail; sesam stores its hash. A new invitation to the same address replaces the earlier one.

The link's page shows what the invitation is about with `GET /organization/invitation?token=…` and accepts with `POST /organization/invitations/accept {token}`. The person must be signed in **with the invited e-mail address**; otherwise the answer is `403 invitation_other_email`.

People whose e-mail address is confirmed (`EmailVerified`) also see their invitations without the link (`GET /organization/my-invitations`) and answer them by `invitation_id`.

Without `InvitationURL`, no e-mail is sent; `org.Invite` returns the token to apps that deliver it themselves.

## Teams

Teams group members inside an organization. Teams are created, renamed and deleted with `team:create`, `team:update` and `team:delete`; `team:update` also adds and removes people, who must have access to the organization. Anyone can leave a team. Removing someone from the organization takes them out of its teams.

## The active organization

`POST /organization/set-active {organization_id, team_id?}` remembers for the current session which organization (and team) it works in; `GET /organization/active` answers `{organization, team, roles}`. It goes when the session ends or the person loses access. Endpoints that take `organization_id` use the active organization when it is left out.

## Options

| Option | Default | Meaning |
|---|---|---|
| `Roles` | `DefaultRoles()` | Roles and their permissions. Names: `a-z`, digits, `_`, `-`. |
| `CreatorRole` | `owner` | Given to whoever creates an organization; every organization keeps one. |
| `DefaultRole` | `member` | Given to invited people when no role is named. |
| `MaxMembers` | 100 | Members per organization; negative means no limit. |
| `MaxOrganizations` | no limit | Organizations a person can be a direct member of. |
| `MaxDepth` | 8 | Levels of nesting, the top level included. |
| `InvitationURL` | – | Link in the invitation e-mail; needs `Config.SendEmail`. |
| `InvitationEmail` | `DefaultInvitationEmail` | Writes the e-mail (English, text and HTML). |
| `InvitationTTL` | 7 days | How long an invitation can be accepted. |
| `Hooks` | – | `BeforeCreateOrganization` (e.g. let only some people create organizations), `BeforeAddMember`, `BeforeDeleteOrganization`, and after-hooks. |

## In Go

Every method that changes something takes an actor: `organization.As(userID)` checks that person's permissions, `organization.System` is the app itself (an admin page, a script) and checks nothing. For example, an app that creates one organization per customer:

```go
o, _, err := org.CreateOrganization(ctx, organization.System, organization.NewOrganization{
	Name: "Acme", Slug: "acme", Owner: userID,
})
```

`auth.DeleteExpired` also removes invitations whose time is over.

## Endpoints

All need a signed-in person.

| Endpoint | Body or query | Answer |
|---|---|---|
| `GET /organization/list` | | `{organizations}` the person is a direct member of |
| `POST /organization/create` | `{name, slug, logo?, metadata?, parent_id?}` | `{organization, member}` |
| `GET /organization` | `?organization_id=` or `?slug=` | `{organization, roles}` |
| `GET /organization/check-slug` | `?slug=` | `{available}` |
| `POST /organization/update` | `{organization_id?, name?, slug?, logo?, metadata?}` | `{organization}` |
| `POST /organization/delete` | `{organization_id?}` | 204 |
| `GET /organization/children` | `?organization_id=` | `{organizations}` |
| `GET /organization/active` | | `{organization, team, roles}` |
| `POST /organization/set-active` | `{organization_id, team_id?}` (empty id clears) | `{organization, team, roles}` |
| `POST /organization/has-permission` | `{organization_id?, permissions}` | `{allowed}` |
| `GET /organization/members` | `?organization_id=&limit=&offset=` | `{members}` with their users |
| `POST /organization/members/add` | `{organization_id?, user_id, roles?}` | `{member}` |
| `POST /organization/members/update` | `{organization_id?, user_id, roles}` | `{member}` |
| `POST /organization/members/remove` | `{organization_id?, user_id}` | 204 |
| `POST /organization/leave` | `{organization_id?}` | 204 |
| `POST /organization/invite` | `{organization_id?, email, roles?, team_id?}` | `{invitation}` |
| `GET /organization/invitations` | `?organization_id=` | `{invitations}` pending |
| `POST /organization/invitations/cancel` | `{invitation_id}` | 204 |
| `GET /organization/invitation` | `?token=` | `{invitation, organization}` |
| `GET /organization/my-invitations` | | `{invitations}` (confirmed address only) |
| `POST /organization/invitations/accept` | `{token}` or `{invitation_id}` | `{member}` |
| `POST /organization/invitations/reject` | `{token}` or `{invitation_id}` | 204 |
| `GET /organization/teams` | `?organization_id=` | `{teams}` |
| `POST /organization/teams/create` | `{organization_id?, name}` | `{team}` |
| `POST /organization/teams/update` | `{team_id, name}` | `{team}` |
| `POST /organization/teams/delete` | `{team_id}` | 204 |
| `GET /organization/teams/members` | `?team_id=` | `{members}` |
| `POST /organization/teams/members/add` | `{team_id, user_id}` | `{member}` |
| `POST /organization/teams/members/remove` | `{team_id, user_id}` | 204 |

Organizations a person has no access to answer `404 organization_not_found`, the same as ones that do not exist. Members without the permission get `403 organization_forbidden`.

## Tables

`auth_organization_organizations`, `_members`, `_invitations`, `_teams`, `_team_members` and `_active`. Deleting a user removes their memberships, team places and active choices; an organization whose only owner is deleted keeps its other members, and the app (as `System`) or an owner of an organization above it can name a new owner.
