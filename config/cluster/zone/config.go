package zone

import "github.com/crossplane/upjet/v2/pkg/config"

// Configure configures the powerdns_zone resource.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("powerdns_zone", func(r *config.Resource) {
		r.ShortGroup = "zone"
	})
}
