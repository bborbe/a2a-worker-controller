// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package pkg

import (
	"context"
	"sync"

	agentv1 "github.com/bborbe/agent-task-executor/k8s/apis/agent.benjamin-borbe.de/v1"
	"github.com/bborbe/errors"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	gatewayv1 "sigs.k8s.io/gateway-api/apis/v1"
)

// The defaults for the k8s backend's settings.
const (
	// DefaultKubernetesTemplateConfig is the Config every worker is cloned from. Cloning a
	// live Config keeps the image pin, resources and priority class in the one place the chart
	// already maintains them, so a worker never runs an image the shared pod does not.
	DefaultKubernetesTemplateConfig = "claude-interactive"
	// DefaultKubernetesIngressClassName is the ingress class every worker Ingress uses.
	DefaultKubernetesIngressClassName = "traefik"
)

// KubernetesConfig holds the k8s backend's settings. It carries no credential: a worker's
// shared credentials are copied from its template's Secret inside the cluster, and its own
// token is minted per worker and returned once.
type KubernetesConfig struct {
	// Namespace is where every worker Config, Secret, Service and Ingress is written.
	Namespace string
	// TemplateConfig names the Config every worker is cloned from.
	TemplateConfig string
	// AgentNameBase prefixes the name each worker's Agent Card advertises.
	AgentNameBase string
	// IngressDomain is the parent domain of every worker host, so a worker named
	// a2a-worker-<id> is served at https://a2a-worker-<id>.<IngressDomain>/a2a.
	IngressDomain string
	// IngressClassName is the ingress class every worker Ingress uses.
	IngressClassName string
	// TLSSecretName names the wildcard certificate Secret covering IngressDomain.
	TLSSecretName string
	// WorkerGatewayName names the Gateway API gateway every worker HTTPRoute attaches to.
	// Non-empty switches the worker exposure from a per-worker Ingress to a per-worker
	// HTTPRoute — for a cluster whose edge is a Gateway rather than an ingress controller.
	WorkerGatewayName string
	// WorkerGatewayNamespace is the namespace of WorkerGatewayName. Empty means the worker's
	// own namespace (the Gateway must then live there). A cross-namespace parentRef needs no
	// ReferenceGrant — Gateway API governs Route attachment through the Gateway listener's
	// allowedRoutes.namespaces — but the listener must allow routes from the worker namespace.
	WorkerGatewayNamespace string
	// WorkerHealthCheckPath is the request path of the GKE HealthCheckPolicy created for each
	// worker Service in gateway mode. Empty = no policy (the gateway's default health check is
	// GET /, which the worker answers 404, so the backend reads UNHEALTHY and the host answers
	// 503 no healthy upstream). Set it to the path the worker serves, e.g. /healthz.
	WorkerHealthCheckPath string
	// WorkerPriorityClass is the PriorityClass every worker pod runs under. Empty keeps the
	// template's class. It exists because a class carries its own ResourceQuota on the cluster:
	// workers that inherited the template's class would share the template's pod cap, which the
	// template's own pod already fills.
	WorkerPriorityClass string
	// EgressAllow lists the destinations each worker's NetworkPolicy allows, on top of DNS: an
	// in-cluster namespace (optionally narrowed to a pod label) or an external CIDR. Everything
	// not named here — the rest of the public internet included — is denied.
	EgressAllow []EgressDestination
	// TeamVault resolves a declared secret's key to its value. A nil resolver refuses any
	// create that declares a secret, rather than writing a Config whose pod would start
	// without the credential it was told to expect.
	TeamVault TeamVaultResolver
}

// DefaultKubernetesConfig is the k8s backend's configuration before the deployment-specific
// values (namespace, domain, certificate) are set.
func DefaultKubernetesConfig() KubernetesConfig {
	return KubernetesConfig{
		TemplateConfig:   DefaultKubernetesTemplateConfig,
		AgentNameBase:    DefaultAgentNameBase,
		IngressClassName: DefaultKubernetesIngressClassName,
		TeamVault:        NewTeamVaultResolver(),
	}
}

//counterfeiter:generate -o ../mocks/pkg-kubernetes-client.go --fake-name PkgKubernetesClient . KubernetesClient

// KubernetesClient is the k8s backend's only door to the cluster. It is injected, so the
// backend reads no global and a test drives it with a mock — no cluster required. Every call
// is scoped to the one namespace the client was built for.
type KubernetesClient interface {
	// GetConfig returns the named Config.
	GetConfig(ctx context.Context, name string) (*agentv1.Config, error)
	// ListConfigs returns every Config matching labelSelector.
	ListConfigs(ctx context.Context, labelSelector string) ([]agentv1.Config, error)
	// CreateConfig creates config and returns it as stored, carrying its uid.
	CreateConfig(ctx context.Context, config *agentv1.Config) (*agentv1.Config, error)
	// DeleteConfig deletes the named Config. Its owned objects are garbage-collected.
	DeleteConfig(ctx context.Context, name string) error
	// GetSecret returns the named Secret.
	GetSecret(ctx context.Context, name string) (*corev1.Secret, error)
	// CreateSecret creates secret.
	CreateSecret(ctx context.Context, secret *corev1.Secret) error
	// CreateService creates service.
	CreateService(ctx context.Context, service *corev1.Service) error
	// CreateIngress creates ingress.
	CreateIngress(ctx context.Context, ingress *networkingv1.Ingress) error
	// CreateHTTPRoute creates a Gateway API HTTPRoute.
	CreateHTTPRoute(ctx context.Context, route *gatewayv1.HTTPRoute) error
	// CreateHealthCheckPolicy creates a GKE HealthCheckPolicy (networking.gke.io/v1).
	CreateHealthCheckPolicy(ctx context.Context, policy *unstructured.Unstructured) error
	// CreateNetworkPolicy creates policy.
	CreateNetworkPolicy(ctx context.Context, policy *networkingv1.NetworkPolicy) error
}

// kubernetesBackend runs each worker as a per-task pod in the cluster. It writes one
// `type: service` Config per worker, which the agent executor reconciles into a StatefulSet,
// plus the worker's own token Secret, Service and Ingress. What those objects contain is the
// builder's business; this type only sequences the reads and writes around them.
//
// It holds no worker state between calls. Every list reads the Configs the controller label
// marks, so a controller restart loses nothing.
//
// Deletion is a single call by design: the Secret, Service and Ingress carry the Config as
// their owner, and the executor's StatefulSet does too, so deleting the Config lets the
// garbage collector remove every object create made.
type kubernetesBackend struct {
	client         KubernetesClient
	builder        WorkerResourceBuilder
	templateConfig string
	// teamVault resolves a declared secret's key to its value. It is held here rather than read
	// off the builder's config because the builder renders objects and never talks outward: a
	// resolver on it would put a network call behind a type whose whole contract is that every
	// method is a pure function of its arguments.
	teamVault TeamVaultResolver
	// mutex serializes Create, because its dedup read happens before the writes that act on
	// it, so two overlapping creates for one task could otherwise start two workers. It closes
	// that race within this process only.
	mutex sync.Mutex
}

var _ WorkerBackend = (*kubernetesBackend)(nil)

// NewKubernetesBackend creates the WorkerBackend that runs each worker as a per-task pod.
//
// client is the backend's only door to the cluster and builder renders every object a worker
// is made of; both are injected, so a test drives the backend without a cluster.
// templateConfig names the Config every worker is cloned from.
func NewKubernetesBackend(
	client KubernetesClient,
	builder WorkerResourceBuilder,
	templateConfig string,
	teamVault TeamVaultResolver,
) WorkerBackend {
	return &kubernetesBackend{
		client:         client,
		builder:        builder,
		templateConfig: templateConfig,
		teamVault:      teamVault,
	}
}

// Create starts one worker pod for the requested task and returns it with its own freshly
// minted bearer token.
//
// ⚠️ A TASK THAT ALREADY HAS A WORKER IS ANSWERED WITH IT, NOT STARTED TWICE. Only one worker is
// ever started per task, so a second create finds the existing Config and returns that worker with
// Reused set — the same contract the docker backend keeps. That is what makes a retried spawn
// recover the live worker instead of reaping and recreating it, the path that minted a second
// worker id on 2026-10-20.
func (b *kubernetesBackend) Create(
	ctx context.Context,
	req CreateRequest,
) (*CreateResponse, error) {
	b.mutex.Lock()
	defer b.mutex.Unlock()

	configs, err := b.listConfigs(ctx)
	if err != nil {
		return nil, err
	}
	if existing := configs.byTask(req.Task); existing != nil {
		return b.reuseExistingWorker(ctx, *existing)
	}

	resolved, err := b.resolveDeclaredSecrets(ctx, req)
	if err != nil {
		return nil, err
	}

	template, err := b.client.GetConfig(ctx, b.templateConfig)
	if err != nil {
		return nil, errors.Wrapf(ctx, err, "get template config %s failed", b.templateConfig)
	}
	if template.Spec.SecretName == "" {
		return nil, errors.Errorf(
			ctx,
			"template config %s names no secret to copy credentials from",
			b.templateConfig,
		)
	}
	templateSecret, err := b.client.GetSecret(ctx, template.Spec.SecretName)
	if err != nil {
		return nil, errors.Wrapf(
			ctx,
			err,
			"get template secret %s failed",
			template.Spec.SecretName,
		)
	}

	workerID, err := newWorkerID(ctx)
	if err != nil {
		return nil, err
	}
	token, err := newToken(ctx)
	if err != nil {
		return nil, err
	}

	// The Config is written first because it is the owner the other three objects point at.
	// Its StatefulSet may reach the kubelet before the Secret exists; the kubelet retries a
	// pod whose envFrom Secret is missing, so the pod starts as soon as the Secret lands.
	created, err := b.client.CreateConfig(
		ctx,
		b.builder.BuildConfig(*template, workerID, req.Task),
	)
	if err != nil {
		return nil, errors.Wrap(ctx, err, "create worker config failed")
	}

	if err := b.createChildren(ctx, *created, *templateSecret, token, resolved); err != nil {
		// Deleting the Config garbage-collects whatever children were already written, so a
		// failed create leaves nothing behind for list to report.
		if deleteErr := b.client.DeleteConfig(ctx, created.Name); deleteErr != nil {
			return nil, errors.Wrapf(
				ctx,
				err,
				"create worker objects failed, and rollback delete of config %s failed too: %v",
				created.Name,
				deleteErr,
			)
		}
		return nil, err
	}

	return &CreateResponse{Worker: b.workerFor(*created), Token: token}, nil
}

// reuseExistingWorker answers a create whose task already has a worker: the existing worker and the
// token from its own Secret, or the refusal naming that worker when no token can be read.
//
// ⚠️ THE TOKEN COMES FROM THE WORKER'S OWN SECRET, WHICH IS WHY NO STORE IS NEEDED. `createChildren`
// writes it under `INTERACTIVE_AUTH_TOKEN` and `childMeta` names that Secret exactly as its owning
// Config, so the credential a repeated create needs is already in the cluster and survives a
// controller restart for free. The docker backend keeps a file store only because a container has
// nowhere else to keep one.
func (b *kubernetesBackend) reuseExistingWorker(
	ctx context.Context,
	existing agentv1.Config,
) (*CreateResponse, error) {
	token, err := b.storedToken(ctx, existing)
	if err != nil {
		return nil, err
	}
	if token == "" {
		// ⚠️ THE WORKER ID IS THE POINT OF THIS REFUSAL, NOT DECORATION. It is the only handle a
		// caller gets on a worker it cannot authenticate to, and `stop` resolves ownership from
		// that id alone — so naming it is what turns an unreachable worker into a reaped one.
		// This branch covers a worker whose Secret is gone or carries no token, not the ordinary
		// retry, which is answered above.
		return nil, errors.Errorf(
			ctx,
			"task %q already has worker %q, whose token this controller could not read; "+
				"stop that worker and create another",
			existing.Annotations[taskAnnotation],
			b.workerFor(existing).WorkerID,
		)
	}
	return &CreateResponse{
		Worker: b.workerFor(existing),
		Token:  token,
		Reused: true,
	}, nil
}

// storedToken returns the token the worker's own Secret carries, or the empty string when the
// Secret is absent or holds no token. An absent entry is not an error: it means this worker cannot
// be handed back, which the caller turns into the refusal naming its id.
func (b *kubernetesBackend) storedToken(
	ctx context.Context,
	owner agentv1.Config,
) (string, error) {
	secretName := owner.Spec.SecretName
	if secretName == "" {
		secretName = owner.Name
	}
	secret, err := b.client.GetSecret(ctx, secretName)
	if err != nil {
		if apierrors.IsNotFound(errors.Cause(err)) {
			return "", nil
		}
		return "", errors.Wrapf(ctx, err, "get worker secret %s failed", secretName)
	}
	return string(secret.Data[tokenEnvName]), nil
}

// resolveDeclaredSecrets settles everything a create can be refused for before any cluster
// object is written, and returns the values the worker's Secret will carry.
//
// ⚠️ A DECLARED MOUNT IS REFUSED ON THIS BACKEND RATHER THAN IGNORED. k8s worker mounts are out of
// scope for this change, and a create that accepted the field and dropped it would hand back a
// worker the caller believes can reach its vault — the same silent failure the docker path
// refuses at, only discovered later and further from its cause.
//
// Resolution happens here rather than after the Config is written, so a TeamVault outage leaves
// the cluster untouched instead of a Config whose owner has no Secret behind it.
func (b *kubernetesBackend) resolveDeclaredSecrets(
	ctx context.Context,
	req CreateRequest,
) ([]ResolvedSecret, error) {
	if len(req.Mounts) > 0 {
		return nil, errors.Errorf(
			ctx,
			"the k8s backend does not support declared mounts; %d were requested",
			len(req.Mounts),
		)
	}
	if err := ValidateSecrets(ctx, req.Secrets); err != nil {
		return nil, err
	}
	return resolveSecrets(ctx, b.teamVault, req.Secrets)
}

// createChildren writes the worker's NetworkPolicy, token Secret, Service and Ingress, each
// owned by owner.
//
// The NetworkPolicy is written before the Secret on purpose. The pod cannot start until its
// envFrom Secret exists, so a policy that lands first is in force before the worker's first
// connection — there is no window in which a worker runs with unrestricted egress.
func (b *kubernetesBackend) createChildren(
	ctx context.Context,
	owner agentv1.Config,
	templateSecret corev1.Secret,
	token string,
	secrets []ResolvedSecret,
) error {
	if err := b.client.CreateNetworkPolicy(ctx, b.builder.BuildNetworkPolicy(owner)); err != nil {
		return errors.Wrap(ctx, err, "create worker network policy failed")
	}
	if err := b.client.CreateSecret(
		ctx,
		b.builder.BuildSecret(owner, templateSecret, token, secrets),
	); err != nil {
		return errors.Wrap(ctx, err, "create worker secret failed")
	}
	if err := b.client.CreateService(ctx, b.builder.BuildService(owner)); err != nil {
		return errors.Wrap(ctx, err, "create worker service failed")
	}
	if b.builder.HTTPRouteEnabled() {
		return b.createGatewayExposure(ctx, owner)
	}
	if err := b.client.CreateIngress(ctx, b.builder.BuildIngress(owner)); err != nil {
		return errors.Wrap(ctx, err, "create worker ingress failed")
	}
	return nil
}

// createGatewayExposure writes the worker's HTTPRoute and, when a health check path is
// configured, its GKE HealthCheckPolicy.
func (b *kubernetesBackend) createGatewayExposure(
	ctx context.Context,
	owner agentv1.Config,
) error {
	if err := b.client.CreateHTTPRoute(ctx, b.builder.BuildHTTPRoute(owner)); err != nil {
		return errors.Wrap(ctx, err, "create worker httproute failed")
	}
	policy := b.builder.BuildHealthCheckPolicy(owner)
	if policy == nil {
		return nil
	}
	if err := b.client.CreateHealthCheckPolicy(ctx, policy); err != nil {
		return errors.Wrap(ctx, err, "create worker health check policy failed")
	}
	return nil
}

// List returns every worker this controller owns, rebuilt from the labelled Configs on every
// call. A Config without the controller label — the chart's own `claude-interactive` among
// them — is never returned.
func (b *kubernetesBackend) List(ctx context.Context) (*ListResponse, error) {
	configs, err := b.listConfigs(ctx)
	if err != nil {
		return nil, err
	}
	workers := make([]Worker, 0, len(configs))
	for _, config := range configs {
		workers = append(workers, b.workerFor(config))
	}
	return &ListResponse{Workers: workers}, nil
}

// Stop deletes the worker the request names, resolving ownership from the Config's own
// labels. A worker the controller does not own — or one that does not exist — is refused with
// an error and left untouched, so a stop can never reach a Config the chart rendered.
func (b *kubernetesBackend) Stop(ctx context.Context, req StopRequest) (*StopResponse, error) {
	configs, err := b.listConfigs(ctx)
	if err != nil {
		return nil, err
	}
	config := configs.byWorkerID(req.WorkerID)
	if config == nil {
		return nil, errors.Errorf(ctx, "worker %q is not owned by this controller", req.WorkerID)
	}
	if err := b.client.DeleteConfig(ctx, config.Name); err != nil {
		return nil, errors.Wrap(ctx, err, "delete worker config failed")
	}
	worker := b.workerFor(*config)
	worker.State = WorkerStateStopped
	return &StopResponse{Worker: worker}, nil
}

// listConfigs reads every Config carrying the controller label. The selector is the whole
// ownership rule: the API server does the filtering, so no other call here can reach a Config
// this controller did not create.
func (b *kubernetesBackend) listConfigs(ctx context.Context) (workerConfigs, error) {
	configs, err := b.client.ListConfigs(ctx, controllerLabel+"="+controllerLabelValue)
	if err != nil {
		return nil, errors.Wrap(ctx, err, "list worker configs failed")
	}
	owned := make(workerConfigs, 0, len(configs))
	for _, config := range configs {
		// Re-checked here rather than trusted to the selector, so a client that ignored it
		// still cannot hand a foreign Config to stop.
		if config.Labels[controllerLabel] != controllerLabelValue {
			continue
		}
		if config.Labels[workerIDLabel] == "" || config.Annotations[taskAnnotation] == "" {
			continue
		}
		owned = append(owned, config)
	}
	return owned, nil
}

// workerFor renders a worker Config as the control API's Worker shape. A Config that exists
// is reported running; its pod's readiness is the worker's own card to answer.
func (b *kubernetesBackend) workerFor(config agentv1.Config) Worker {
	return Worker{
		WorkerID: WorkerID(config.Labels[workerIDLabel]),
		Task:     TaskName(config.Annotations[taskAnnotation]),
		A2AURL:   b.builder.A2AURL(config.Name),
		Backend:  BackendKubernetes,
		State:    WorkerStateRunning,
	}
}

// workerConfigs is the set of Configs this controller owns, as listConfigs read it.
type workerConfigs []agentv1.Config

// byTask returns the Config serving task, or nil when none does. It is what makes a repeated
// create a no-op rather than a second worker.
func (c workerConfigs) byTask(task TaskName) *agentv1.Config {
	for index := range c {
		if c[index].Annotations[taskAnnotation] == string(task) {
			return &c[index]
		}
	}
	return nil
}

// byWorkerID returns the Config carrying workerID, or nil when none does.
func (c workerConfigs) byWorkerID(workerID WorkerID) *agentv1.Config {
	for index := range c {
		if c[index].Labels[workerIDLabel] == string(workerID) {
			return &c[index]
		}
	}
	return nil
}
