package glesys

import (
	"context"
	"fmt"
	"strings"

	"github.com/glesys/glesys-go/v8"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceGlesysDatabaseInstanceDB() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceGlesysDatabaseInstanceDBCreate,
		ReadContext:   resourceGlesysDatabaseInstanceDBRead,
		DeleteContext: resourceGlesysDatabaseInstanceDBDelete,
		Importer: &schema.ResourceImporter{
			StateContext: resourceGlesysDatabaseChildImport,
		},

		Description: "Create a logical database in a GleSYS DBaaS instance (glesys_database).",

		Schema: map[string]*schema.Schema{
			"instanceid": {
				Description: "ID of the DBaaS instance (glesys_database) to create the database in.",
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
			},
			"name": {
				Description: "Name of the database.",
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
			},
		},
	}
}

func resourceGlesysDatabaseInstanceDBCreate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*glesys.Client)

	instanceID := d.Get("instanceid").(string)
	name := d.Get("name").(string)

	unlock := lockDatabaseInstance(instanceID)
	defer unlock()

	details, err := client.Databases.CreateDatabase(ctx, glesys.CreateInstanceDatabaseParams{
		InstanceID: instanceID,
		Name:       name,
	})
	if err != nil {
		return diag.Errorf("error creating database %s in instance %s: %v", name, instanceID, err)
	}

	for _, db := range details.Databases {
		if db.Name == name {
			d.SetId(db.DatabaseID)
			break
		}
	}
	if d.Id() == "" {
		return diag.Errorf("database %s was created but not found in instance %s", name, instanceID)
	}

	if err := waitForDatabaseInstanceRunning(ctx, client, instanceID); err != nil {
		return diag.Errorf("error waiting for database instance (%s) after creating database %s: %v", instanceID, name, err)
	}

	return resourceGlesysDatabaseInstanceDBRead(ctx, d, m)
}

func resourceGlesysDatabaseInstanceDBRead(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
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

	for _, db := range details.Databases {
		if db.DatabaseID == d.Id() {
			d.Set("name", db.Name)
			return nil
		}
	}

	// Database no longer exists in the instance
	d.SetId("")
	return nil
}

func resourceGlesysDatabaseInstanceDBDelete(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*glesys.Client)

	instanceID := d.Get("instanceid").(string)
	unlock := lockDatabaseInstance(instanceID)
	defer unlock()

	if err := client.Databases.DeleteDatabase(ctx, d.Id()); err != nil {
		return diag.Errorf("error deleting database %s: %v", d.Id(), err)
	}

	if err := waitForDatabaseInstanceRunning(ctx, client, instanceID); err != nil {
		return diag.Errorf("error waiting for database instance (%s) after deleting database %s: %v", instanceID, d.Id(), err)
	}

	d.SetId("")
	return nil
}

// resourceGlesysDatabaseChildImport imports resources belonging to a DBaaS
// instance using the format "<instanceid>,<id>".
func resourceGlesysDatabaseChildImport(ctx context.Context, d *schema.ResourceData, m interface{}) ([]*schema.ResourceData, error) {
	parts := strings.Split(d.Id(), ",")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return nil, fmt.Errorf("unexpected import ID %q, expected format: <instanceid>,<id>", d.Id())
	}

	d.Set("instanceid", parts[0])
	d.SetId(parts[1])

	return []*schema.ResourceData{d}, nil
}
