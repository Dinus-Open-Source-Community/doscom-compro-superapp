package seeder

import (
	"log"
	"time"

	"gorm.io/gorm"
)

type roleSeed struct {
	Key         string
	Name        string
	GroupName   string
	Division    *string
	Level       int
	Description string
}

type permissionSeed struct {
	Key         string
	Description string
}

func SeedRBAC(db *gorm.DB) {
	now := time.Now()

	roles := []roleSeed{
		{Key: "super_admin", Name: "Super Admin", GroupName: "admin", Division: nil, Level: 1, Description: "Full system administrator"},
		{Key: "bph", Name: "BPH", GroupName: "koor", Division: strPtr("bph"), Level: 2, Description: "BPH coordinator"},
		{Key: "koor_pemro", Name: "Koordinator Pemrograman", GroupName: "koor", Division: strPtr("pemro"), Level: 2, Description: "Pemrograman coordinator"},
		{Key: "koor_jaringan", Name: "Koordinator Jaringan", GroupName: "koor", Division: strPtr("jaringan"), Level: 2, Description: "Jaringan coordinator"},
		{Key: "koor_data", Name: "Koordinator Data", GroupName: "koor", Division: strPtr("data"), Level: 2, Description: "Data coordinator"},
		{Key: "koor_medcrev", Name: "Koordinator Media Creative", GroupName: "koor", Division: strPtr("medcrev"), Level: 2, Description: "Media Creative coordinator"},
		{Key: "pemro_anggota", Name: "Anggota Pemrograman", GroupName: "pengurus", Division: strPtr("pemro"), Level: 3, Description: "Pemrograman member"},
		{Key: "jaringan_anggota", Name: "Anggota Jaringan", GroupName: "pengurus", Division: strPtr("jaringan"), Level: 3, Description: "Jaringan member"},
		{Key: "data_anggota", Name: "Anggota Data", GroupName: "pengurus", Division: strPtr("data"), Level: 3, Description: "Data member"},
		{Key: "medcrev_anggota", Name: "Anggota Media Creative", GroupName: "pengurus", Division: strPtr("medcrev"), Level: 3, Description: "Media Creative member"},
		{Key: "bph_anggota", Name: "Anggota BPH", GroupName: "pengurus", Division: strPtr("bph"), Level: 3, Description: "BPH member"},
	}

	permissions := []permissionSeed{
		{Key: "user:read:self", Description: "Read own user profile"},
		{Key: "user:update:self", Description: "Update own user profile"},
		{Key: "user:change_password:self", Description: "Change own password"},
		{Key: "pengurus:read:self", Description: "Read own pengurus profile"},
		{Key: "pengurus:create:self", Description: "Create own pengurus profile"},
		{Key: "pengurus:update:self", Description: "Update own pengurus profile"},
		{Key: "blog:read:admin", Description: "Read blog admin data"},
		{Key: "blog:create", Description: "Create blog"},
		{Key: "blog:update", Description: "Update blog"},
		{Key: "blog:delete", Description: "Delete blog"},
		{Key: "blog:set_status", Description: "Set blog status"},
		{Key: "gallery:create", Description: "Create gallery item"},
		{Key: "gallery:delete", Description: "Delete gallery item"},
		{Key: "work:read:admin", Description: "Read work admin data"},
		{Key: "work:create", Description: "Create work"},
		{Key: "work:update", Description: "Update work"},
		{Key: "work:delete", Description: "Delete work"},
		{Key: "work:moderate_status", Description: "Moderate work status"},
		{Key: "pengurus:read:division", Description: "Read pengurus in own division"},
		{Key: "pengurus:read:any", Description: "Read pengurus in any division"},
		{Key: "pengurus:create:division", Description: "Create pengurus in own division"},
		{Key: "pengurus:create:any", Description: "Create pengurus in any division"},
		{Key: "pengurus:update:division", Description: "Update pengurus in own division"},
		{Key: "pengurus:update:any", Description: "Update pengurus in any division"},
		{Key: "pengurus:delete:division", Description: "Delete pengurus in own division"},
		{Key: "pengurus:delete:any", Description: "Delete pengurus in any division"},
		{Key: "user:read:division", Description: "Read users in own division"},
		{Key: "user:read:any", Description: "Read any user"},
		{Key: "user:create:division", Description: "Create user in own division"},
		{Key: "user:create:any", Description: "Create user in any division"},
		{Key: "user:update:division", Description: "Update user in own division"},
		{Key: "user:update:any", Description: "Update any user"},
		{Key: "user:delete:division", Description: "Delete user in own division"},
		{Key: "user:delete:any", Description: "Delete any user"},
		{Key: "user:create_super_admin", Description: "Create super admin user"},
		{Key: "user:read_super_admin", Description: "Read super admin users"},
		{Key: "user:change_password:any", Description: "Change another user's password"},
		{Key: "upload:create", Description: "Upload file"},
		{Key: "upload:read:own", Description: "Read own uploaded files"},
		{Key: "upload:read:any", Description: "Read any uploaded file"},
		{Key: "upload:delete:own", Description: "Delete own uploaded files"},
		{Key: "upload:delete:any", Description: "Delete any uploaded file"},
	}

	for _, role := range roles {
		if err := db.Exec(`
			INSERT INTO roles (key, name, group_name, division, level, description, is_active, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, TRUE, ?, ?)
			ON CONFLICT (key) DO UPDATE SET
				name = EXCLUDED.name,
				group_name = EXCLUDED.group_name,
				division = EXCLUDED.division,
				level = EXCLUDED.level,
				description = EXCLUDED.description,
				is_active = TRUE,
				updated_at = EXCLUDED.updated_at
		`, role.Key, role.Name, role.GroupName, role.Division, role.Level, role.Description, now, now).Error; err != nil {
			log.Fatalf("failed to seed role %s: %v", role.Key, err)
		}
	}

	for _, permission := range permissions {
		if err := db.Exec(`
			INSERT INTO permissions (key, description, created_at, updated_at)
			VALUES (?, ?, ?, ?)
			ON CONFLICT (key) DO UPDATE SET
				description = EXCLUDED.description,
				updated_at = EXCLUDED.updated_at
		`, permission.Key, permission.Description, now, now).Error; err != nil {
			log.Fatalf("failed to seed permission %s: %v", permission.Key, err)
		}
	}

	baseAuthenticated := []string{
		"user:read:self",
		"user:update:self",
		"user:change_password:self",
		"pengurus:read:self",
		"pengurus:create:self",
		"pengurus:update:self",
		"upload:create",
		"upload:read:own",
		"upload:delete:own",
	}

	rolePermissions := map[string][]string{
		"super_admin": appendPermissions(baseAuthenticated,
			"blog:read:admin",
			"blog:create",
			"blog:update",
			"blog:delete",
			"blog:set_status",
			"gallery:create",
			"gallery:delete",
			"work:read:admin",
			"work:create",
			"work:update",
			"work:delete",
			"work:moderate_status",
			"pengurus:read:any",
			"pengurus:create:any",
			"pengurus:update:any",
			"pengurus:delete:any",
			"user:read:any",
			"user:create:any",
			"user:update:any",
			"user:delete:any",
			"user:create_super_admin",
			"user:read_super_admin",
			"user:change_password:any",
			"upload:read:any",
			"upload:delete:any",
		),
		"bph": appendPermissions(baseAuthenticated,
			"work:read:admin",
			"work:create",
			"work:moderate_status",
			"work:delete",
			"pengurus:read:division",
			"pengurus:create:division",
			"pengurus:update:division",
			"pengurus:delete:division",
			"user:read:division",
			"user:create:division",
			"user:update:division",
			"user:delete:division",
		),
		"koor_medcrev": appendPermissions(baseAuthenticated,
			"blog:read:admin",
			"blog:create",
			"blog:update",
			"blog:delete",
			"blog:set_status",
			"gallery:create",
			"gallery:delete",
			"work:read:admin",
			"work:create",
			"work:update",
			"work:delete",
			"pengurus:read:division",
			"pengurus:create:division",
			"pengurus:update:division",
			"pengurus:delete:division",
			"user:read:division",
			"user:create:division",
			"user:update:division",
			"user:delete:division",
		),
		"koor_pemro":       koorDivisionPermissions(baseAuthenticated),
		"koor_jaringan":    koorDivisionPermissions(baseAuthenticated),
		"koor_data":        koorDivisionPermissions(baseAuthenticated),
		"pemro_anggota":    appendPermissions(baseAuthenticated),
		"jaringan_anggota": appendPermissions(baseAuthenticated),
		"data_anggota":     appendPermissions(baseAuthenticated),
		"medcrev_anggota":  appendPermissions(baseAuthenticated),
		"bph_anggota":      appendPermissions(baseAuthenticated),
	}

	for roleKey, permissionKeys := range rolePermissions {
		for _, permissionKey := range permissionKeys {
			if err := db.Exec(`
				INSERT INTO role_permissions (role_id, permission_id)
				SELECT r.id, p.id
				FROM roles r, permissions p
				WHERE r.key = ? AND p.key = ?
				ON CONFLICT (role_id, permission_id) DO NOTHING
			`, roleKey, permissionKey).Error; err != nil {
				log.Fatalf("failed to seed role permission role=%s permission=%s: %v", roleKey, permissionKey, err)
			}
		}
	}
}

func strPtr(value string) *string {
	return &value
}

func appendPermissions(base []string, permissions ...string) []string {
	result := make([]string, 0, len(base)+len(permissions))
	result = append(result, base...)
	result = append(result, permissions...)

	return result
}

func koorDivisionPermissions(base []string) []string {
	return appendPermissions(base,
		"work:read:admin",
		"work:create",
		"work:update",
		"work:delete",
		"pengurus:read:division",
		"pengurus:create:division",
		"pengurus:update:division",
		"pengurus:delete:division",
		"user:read:division",
		"user:create:division",
		"user:update:division",
		"user:delete:division",
	)
}
