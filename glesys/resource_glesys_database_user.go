package glesys

import (
	"context"
	"strings"

	"github.com/glesys/glesys-go/v8"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceGlesysDatabaseUser() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceGlesysDatabaseUserCreate,
		ReadContext:   resourceGlesysDatabaseUserRead,
		UpdateContext: resourceGlesysDatabaseUserUpdate,
		DeleteContext: resourceGlesysDatabaseUserDelete,
		Importer: &schema.ResourceImporter{
			StateContext: resourceGlesysDatabaseChildImport,
		},

		Description: "Create an additional user in a GleSYS DBaaS instance (glesys_database). " +
			"The generated password is only available when the user is created, it is not set for imported users.",

		Schema: map[string]*schema.Schema{
			"instanceid": {
				Description: "ID of the DBaaS instance (glesys_database) to create the user in.",
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
			},
			"username": {
				Description: "Database username.",
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
			},
			"password": {
				Description: "Generated password for the user.",
				Type:        schema.TypeString,
				Computed:    true,
				Sensitive:   true,
			},
			"permission": {
				Description: "Permissions for the user on databases in the instance. Not required: if omitted, the permissions assigned by the API when the user is created are kept. When set, the full list of permissions for the user is managed by Terraform.",
				Type:        schema.TypeSet,
				Optional:    true,
				Computed:    true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"databaseid": {
							Description: "ID of the database (glesys_database_instancedb) the permission applies to.",
							Type:        schema.TypeString,
							Required:    true,
						},
						"permission": {
							Description: "Permission level, e.g. `READ` or `WRITE`.",
							Type:        schema.TypeString,
							Required:    true,
						},
					},
				},
			},
		},
	}
}

func expandDatabaseUserPermissions(d *schema.ResourceData) []glesys.DatabaseUserPermission {
	raw := d.Get("permission").(*schema.Set).List()
	perms := make([]glesys.DatabaseUserPermission, 0, len(raw))
	for _, r := range raw {
		p := r.(map[string]interface{})
		perms = append(perms, glesys.DatabaseUserPermission{
			DatabaseID: p["databaseid"].(string),
			Permission: p["permission"].(string),
		})
	}
	return perms
}

func flattenDatabaseUserPermissions(perms []glesys.DatabaseUserPermission) []interface{} {
	out := make([]interface{}, 0, len(perms))
	for _, p := range perms {
		out = append(out, map[string]interface{}{
			"databaseid": p.DatabaseID,
			"permission": p.Permission,
		})
	}
	return out
}

func resourceGlesysDatabaseUserCreate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*glesys.Client)

	instanceID := d.Get("instanceid").(string)
	username := d.Get("username").(string)

	unlock := lockDatabaseInstance(instanceID)
	defer unlock()

	user, details, err := client.Databases.CreateUser(ctx, glesys.CreateDatabaseUserParams{
		InstanceID: instanceID,
		Name:       username,
	})
	if err != nil {
		return diag.Errorf("error creating database user %s in instance %s: %v", username, instanceID, err)
	}

	// The returned user only holds username and password, the userid is
	// found in the users list of the returned instance details.
	userID := user.UserID
	if userID == "" {
		for _, u := range details.Users {
			if u.Name == username {
				userID = u.UserID
				break
			}
		}
	}
	if userID == "" {
		return diag.Errorf("database user %s was created but its userid was not found in instance %s", username, instanceID)
	}

	d.SetId(userID)
	d.Set("password", user.Password)

	if err := waitForDatabaseInstanceRunning(ctx, client, instanceID); err != nil {
		return diag.Errorf("error waiting for database instance (%s) after creating user %s: %v", instanceID, username, err)
	}

	if perms := expandDatabaseUserPermissions(d); len(perms) > 0 {
		if diags := setDatabaseUserPermissions(ctx, client, instanceID, d.Id(), perms); diags.HasError() {
			return diags
		}
	}

	return resourceGlesysDatabaseUserRead(ctx, d, m)
}

func resourceGlesysDatabaseUserRead(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*glesys.Client)

	instanceID := d.Get("instanceid").(string)
	details, err := client.Databases.Details(ctx, instanceID)
	if err != nil {
		if strings.Contains(err.Error(), "HTTP error: 404") {
			d.SetId("")
			return nil
		}
		return diag.Errorf("error reading database instance %s: %v", instanceID, err)
	}

	for _, user := range details.Users {
		if user.UserID == d.Id() {
			d.Set("username", user.Name)
			if err := d.Set("permission", flattenDatabaseUserPermissions(user.Permissions)); err != nil {
				return diag.Errorf("error setting permission: %v", err)
			}
			return nil
		}
	}

	// User no longer exists in the instance
	d.SetId("")
	return nil
}

func resourceGlesysDatabaseUserUpdate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*glesys.Client)

	if d.HasChange("permission") {
		instanceID := d.Get("instanceid").(string)

		unlock := lockDatabaseInstance(instanceID)
		defer unlock()

		if diags := setDatabaseUserPermissions(ctx, client, instanceID, d.Id(), expandDatabaseUserPermissions(d)); diags.HasError() {
			return diags
		}
	}

	return resourceGlesysDatabaseUserRead(ctx, d, m)
}

func resourceGlesysDatabaseUserDelete(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*glesys.Client)

	instanceID := d.Get("instanceid").(string)
	unlock := lockDatabaseInstance(instanceID)
	defer unlock()

	if err := client.Databases.DeleteUser(ctx, d.Id()); err != nil {
		return diag.Errorf("error deleting database user %s: %v", d.Id(), err)
	}

	if err := waitForDatabaseInstanceRunning(ctx, client, instanceID); err != nil {
		return diag.Errorf("error waiting for database instance (%s) after deleting user %s: %v", instanceID, d.Id(), err)
	}

	d.SetId("")
	return nil
}

// setDatabaseUserPermissions replaces the full permission set for a user.
// The caller must hold the instance lock.
func setDatabaseUserPermissions(ctx context.Context, client *glesys.Client, instanceID, userID string, perms []glesys.DatabaseUserPermission) diag.Diagnostics {
	_, err := client.Databases.SetUserPermissions(ctx, glesys.UpdateDatabaseUserPermissionParams{
		UserID:      userID,
		Permissions: perms,
	})
	if err != nil {
		return diag.Errorf("error setting permissions for database user %s: %v", userID, err)
	}

	if err := waitForDatabaseInstanceRunning(ctx, client, instanceID); err != nil {
		return diag.Errorf("error waiting for database instance (%s) after setting permissions for user %s: %v", instanceID, userID, err)
	}
	return nil
}
