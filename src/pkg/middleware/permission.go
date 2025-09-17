package middleware

import (
	"context"
	"log"
	"strings"

	"github.com/Bluebirdsconsult/nerd-base-be/src/pkg/constant"
	"github.com/gofiber/fiber/v2"
)

func PermissionCheck(c *fiber.Ctx) error {
	permPrefix := constant.BaseRole

	roles, ok := c.Locals("roles").([]string)
	if !ok {
		log.Println("No roles found in payload")
		return fiber.NewError(fiber.StatusUnauthorized, "No roles found in payload")
	}

	for _, role := range roles {
		if !strings.HasPrefix(role, permPrefix) {
			continue
		}

		perm := strings.TrimPrefix(role, permPrefix+".")

		if isPermAllowed(perm) {
			setPermissionContext(c, perm)
			return c.Next()
		}

		if higherPerm := findAllowedByHierarchy(perm); higherPerm != "" {
			log.Printf("Permission granted through hierarchy: %s\n", higherPerm)
			setPermissionContext(c, higherPerm)
			return c.Next()
		}
	}

	log.Println("Access denied: insufficient permissions")
	return fiber.NewError(fiber.StatusForbidden, "Access denied: insufficient permissions")
}

func isPermAllowed(perm string) bool {
	allowPerm := map[string]bool{
		constant.RolePermissionUserRead:        false,
		constant.RolePermissionAdminFullAccess: true,
		constant.RolePermissionSuper:           true,
	}
	return allowPerm[perm]
}

func findAllowedByHierarchy(perm string) string {
	roleHierarchy := map[string][]string{
		constant.RolePermissionAdminFullAccess: {
			constant.RolePermissionUserRead,
		},
		constant.RolePermissionSuper: {
			constant.RolePermissionAdminFullAccess,
			constant.RolePermissionUserRead,
		},
	}

	for _, higherPerm := range roleHierarchy[perm] {
		if isPermAllowed(higherPerm) {
			return higherPerm
		}
	}
	return ""
}

func setPermissionContext(c *fiber.Ctx, perm string) {
	ctx := context.WithValue(c.UserContext(), constant.CtxPageName, perm)
	c.SetUserContext(ctx)
}
