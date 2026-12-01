package record

import "github.com/crossplane/upjet/v2/pkg/config"

// Configure configures the powerdns_record resource.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("powerdns_record", func(r *config.Resource) {
		r.ShortGroup = "record"
		r.References["zone"] = config.Reference{
			Type: "github.com/RustyBridge/provider-upjet-powerdns/apis/namespaced/zone/v1alpha1.Zone",
		}
	})
}
