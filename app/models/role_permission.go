package models

type RolePermission struct {
	IDRolePermission uint `json:"id_role_permission"`
	IDRole           uint `json:"id_role"`
	IDModule         uint `json:"id_module"`
	CanCreate        bool `json:"can_create"`
	CanRead          bool `json:"can_read"`
	CanUpdate        bool `json:"can_update"`
	CanDelete        bool `json:"can_delete"`
}
