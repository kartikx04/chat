package rbac

type Permission string

type Role string

const (
	Admin Role = "admin"
	User  Role = "user"
	Guest Role = "guest"
)

const (
	UserCreate Permission = "user:create"
	UserGet    Permission = "user:get"
	UserList   Permission = "user:list"
	UserUpdate Permission = "user:update"
	UserDelete Permission = "user:delete"
)

var RolePermissions = map[string][]Permission{
	"admin": {
		UserCreate, UserGet, UserList, UserUpdate, UserDelete,
	},
	"user": {
		UserGet, UserUpdate, UserDelete,
	},
	"guest": {},
}
