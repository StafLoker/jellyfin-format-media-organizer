package steps

import "jfmo/internal/utils/regex"

// oml-ignore: global-state -- read-only
var servicePattern = regex.Compile(`(?<!DTS[-. ]HD[-. ])\b(NF|AMZN|DSNP|HMAX|ATVP|PCOK|PMTP|iT|STAN|CRAV|MA)\b`)

func (r *ReleaseName) ReadService() {
	r.Info.Service, r.unread = regex.Extract(servicePattern, r.unread)
}
