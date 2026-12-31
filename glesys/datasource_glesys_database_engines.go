package glesys

import (
	"context"

	"github.com/glesys/glesys-go/v8"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func dataSourceGlesysDatabaseEngines() *schema.Resource {
	return &schema.Resource{
		Description: "Get the database engines and the versions that can be used to create a database.",

		ReadContext: dataSourceGlesysDatabaseEnginesRead,
		Schema: map[string]*schema.Schema{
			"engines": {
				Description: "Database engines with the versions that can be used to create a database, newest first. " +
					"Versions that only run on existing databases are not listed.",
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"engine": {
							Description: "Database engine name, as used in `glesys_database.engine`.",
							Type:        schema.TypeString,
							Computed:    true,
						},
						"versions": {
							Description: "Versions that can be used in `glesys_database.engineversion`, newest first.",
							Type:        schema.TypeList,
							Computed:    true,
							Elem:        &schema.Schema{Type: schema.TypeString},
						},
					},
				},
			},
		},
	}
}

func dataSourceGlesysDatabaseEnginesRead(ctx context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
	client := m.(*glesys.Client)

	engines, err := client.Databases.ListEngines(ctx)
	if err != nil {
		return diag.Errorf("could not list database engines: %s", err)
	}

	list := make([]map[string]any, len(*engines))
	for i, engine := range *engines {
		list[i] = map[string]any{
			"engine":   engine.Engine,
			"versions": engine.Versions,
		}
	}

	if err := d.Set("engines", list); err != nil {
		return diag.FromErr(err)
	}
	d.SetId("database-engines")

	return nil
}
