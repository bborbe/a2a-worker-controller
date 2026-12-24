module github.com/bborbe/a2a-worker-controller

go 1.27.5

require (
	github.com/a2aproject/a2a-go/v2 v2.9.0
	github.com/bborbe/agent-task-executor v0.72.5
	github.com/bborbe/errors v1.7.2
	github.com/bborbe/http v1.29.1
	github.com/bborbe/log v1.7.11
	github.com/bborbe/metrics v0.6.17
	github.com/bborbe/run v1.13.1
	github.com/bborbe/sentry v1.11.3
	github.com/bborbe/service v1.12.3
	github.com/bborbe/time v1.27.32
	github.com/bborbe/vault-cli v0.209.0
	github.com/google/uuid v1.6.0
	github.com/gorilla/mux v1.8.1
	github.com/onsi/ginkgo/v2 v2.36.0
	github.com/onsi/gomega v1.45.0
	github.com/prometheus/client_golang v1.25.0
	gopkg.in/yaml.v3 v3.0.1
	k8s.io/api v0.39.0-alpha.0
	k8s.io/apimachinery v0.39.0-alpha.0
	k8s.io/client-go v0.39.0-alpha.0
	sigs.k8s.io/gateway-api v1.7.1
)

require (
	github.com/Masterminds/semver/v3 v3.5.0 // indirect
	github.com/bborbe/argument/v2 v2.13.15 // indirect
	github.com/bborbe/collection v1.21.11 // indirect
	github.com/bborbe/k8s v1.17.1 // indirect
	github.com/bborbe/kv v1.21.33 // indirect
	github.com/bborbe/math v1.4.22 // indirect
	github.com/bborbe/parse v1.12.11 // indirect
	github.com/bborbe/validation v1.5.14 // indirect
	github.com/beorn7/perks v1.0.1 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/davecgh/go-spew v1.1.2-0.20180830191138-d8f796af33cc // indirect
	github.com/fxamacker/cbor/v2 v2.10.0 // indirect
	github.com/getsentry/sentry-go v0.50.0 // indirect
	github.com/go-logr/logr v1.4.4 // indirect
	github.com/go-openapi/jsonpointer v1.0.4 // indirect
	github.com/go-openapi/jsonreference v1.0.3 // indirect
	github.com/go-openapi/swag/conv v0.29.3 // indirect
	github.com/go-openapi/swag/jsonutils v0.29.3 // indirect
	github.com/go-openapi/swag/pools v0.29.3 // indirect
	github.com/go-openapi/swag/typeutils v0.29.3 // indirect
	github.com/go-task/slim-sprig/v3 v3.0.0 // indirect
	github.com/golang/glog v1.2.5 // indirect
	github.com/google/gnostic-models v0.7.2 // indirect
	github.com/google/go-cmp v0.7.0 // indirect
	github.com/google/pprof v0.0.0-20261207092506-5fc685c84086 // indirect
	github.com/munnerz/goautoneg v0.0.0-20191010083416-a7dc8b61c822 // indirect
	github.com/pandatix/go-abnf v0.5.5 // indirect
	github.com/pkg/errors v0.9.1 // indirect
	github.com/pmezard/go-difflib v1.0.1-0.20181226105442-5d4384ee4fb2 // indirect
	github.com/prometheus/client_model v0.6.3 // indirect
	github.com/prometheus/common v0.74.0 // indirect
	github.com/prometheus/procfs v0.23.0 // indirect
	github.com/robfig/cron/v3 v3.0.1 // indirect
	github.com/spf13/pflag v1.1.0 // indirect
	github.com/x448/float16 v0.8.4 // indirect
	go.yaml.in/yaml/v2 v2.4.5 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	golang.org/x/mod v0.43.0 // indirect
	golang.org/x/net v0.64.0 // indirect
	golang.org/x/oauth2 v0.38.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/term v0.48.0 // indirect
	golang.org/x/text v0.44.0 // indirect
	golang.org/x/time v0.16.0 // indirect
	golang.org/x/tools v0.53.0 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
	gopkg.in/evanphx/json-patch.v4 v4.13.0 // indirect
	gopkg.in/inf.v0 v0.9.1 // indirect
	k8s.io/apiextensions-api v0.39.0-alpha.0 // indirect
	k8s.io/apiextensions-apiserver v0.39.0-alpha.0 // indirect
	k8s.io/klog/v2 v2.140.0 // indirect
	k8s.io/kube-openapi v0.0.0-20261124193638-7c5f465a2be7 // indirect
	k8s.io/utils v0.0.0-20261203222508-229abab9d2c4 // indirect
	sigs.k8s.io/json v0.0.0-20260909141634-11ed52e25bc5 // indirect
	sigs.k8s.io/randfill v1.0.0 // indirect
	sigs.k8s.io/structured-merge-diff/v7 v7.0.1 // indirect
	sigs.k8s.io/yaml v1.6.0 // indirect
)

exclude (
	cloud.google.com/go v0.26.0
	k8s.io/api v0.37.0
	k8s.io/apiextensions-apiserver v0.37.0
	k8s.io/apimachinery v0.37.0
	k8s.io/client-go v0.37.0
)
