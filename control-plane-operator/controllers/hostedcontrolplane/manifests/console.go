package manifests

import (
	routev1 "github.com/openshift/api/route/v1"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	policyv1 "k8s.io/api/policy/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// The console operand route contract, in placement mode. The CPO owns the
// default console and downloads Routes in the HCP namespace while console
// placement is enabled (see the infra reconciler's ReconcileConsoleRoutes):
// they carry the platform hostnames and target the operand's console and
// downloads Services. The console-operator owns the custom Routes it
// creates for user-chosen hostnames (console-custom, downloads-custom) and
// applies the complete label set rendered into the console scheduling
// template verbatim (see netutil.ConsoleCustomRouteLabelsForHCP): the CPO
// never writes to the operator's custom Routes.
const (
	// ConsoleRouteName is the name of the default console Route the CPO owns
	// in the HCP namespace while console placement is enabled.
	ConsoleRouteName = "console"
	// DownloadsRouteName is the name of the default CLI downloads Route the
	// CPO owns in the HCP namespace while console placement is enabled.
	DownloadsRouteName = "downloads"
	// ConsoleCustomRouteName is the name of the custom console Route the
	// console-operator creates in the HCP namespace while a user-chosen
	// console hostname is active.
	ConsoleCustomRouteName = "console-custom"
	// DownloadsCustomRouteName is the name of the custom CLI downloads Route
	// the console-operator creates in the HCP namespace while a user-chosen
	// downloads hostname is active.
	DownloadsCustomRouteName = "downloads-custom"
	// ConsoleServiceName is the name of the ClusterIP Service the
	// console-operator creates for the console operand in the HCP namespace.
	ConsoleServiceName = "console"
	// DownloadsServiceName is the name of the ClusterIP Service the
	// console-operator creates for the CLI downloads operand in the HCP
	// namespace.
	DownloadsServiceName = "downloads"
	// ConsoleOperandServicePort is the port the console and downloads
	// Services serve TLS on: in placement mode the operator rewrites the
	// upstream 443->8443 services so the platform router dials the ClusterIP
	// directly.
	ConsoleOperandServicePort = int32(8443)
)

// ConsoleRoute returns the default console Route the CPO owns in the HCP
// namespace while console placement is enabled.
func ConsoleRoute(namespace string) *routev1.Route {
	return &routev1.Route{
		ObjectMeta: metav1.ObjectMeta{
			Name:      ConsoleRouteName,
			Namespace: namespace,
		},
	}
}

// DownloadsRoute returns the default CLI downloads Route the CPO owns in
// the HCP namespace while console placement is enabled.
func DownloadsRoute(namespace string) *routev1.Route {
	return &routev1.Route{
		ObjectMeta: metav1.ObjectMeta{
			Name:      DownloadsRouteName,
			Namespace: namespace,
		},
	}
}

// ConsoleCustomRoute returns the custom console Route the console-operator
// creates in the HCP namespace while a user-chosen console hostname is
// active.
func ConsoleCustomRoute(namespace string) *routev1.Route {
	return &routev1.Route{
		ObjectMeta: metav1.ObjectMeta{
			Name:      ConsoleCustomRouteName,
			Namespace: namespace,
		},
	}
}

// DownloadsCustomRoute returns the custom CLI downloads Route the
// console-operator creates in the HCP namespace while a user-chosen
// downloads hostname is active.
func DownloadsCustomRoute(namespace string) *routev1.Route {
	return &routev1.Route{
		ObjectMeta: metav1.ObjectMeta{
			Name:      DownloadsCustomRouteName,
			Namespace: namespace,
		},
	}
}

// ConsoleOperandRouteNames returns the names of the console operand Routes:
// the CPO-owned defaults and the console-operator's custom Routes. The list
// drives everything that must recognize a console operand Route by name:
// the SNI router's backend emission and two-pass guard, the admission
// labeling of the operator-owned custom Routes, and the Route event watches.
func ConsoleOperandRouteNames() []string {
	return []string{ConsoleRouteName, DownloadsRouteName, ConsoleCustomRouteName, DownloadsCustomRouteName}
}

// IsConsoleOperandRoute reports whether the name is one of the console
// operand Routes: the CPO-owned defaults (console, downloads) or the
// console-operator's custom Routes (console-custom, downloads-custom).
func IsConsoleOperandRoute(name string) bool {
	return name == ConsoleRouteName || name == DownloadsRouteName ||
		name == ConsoleCustomRouteName || name == DownloadsCustomRouteName
}

// The names of the remaining operand resources the console-operator creates
// in the HCP namespace in placement mode (its standard operand names, see
// pkg/api/api.go in the console-operator checkout). The CPO never creates
// these; it only removes them when console placement is turned off (see
// HostedControlPlaneReconciler.cleanupConsoleOperatorOperands).
const (
	// consoleConfigConfigMapName is the operand's console-config ConfigMap.
	consoleConfigConfigMapName = "console-config"
	// trustedCABundleConfigMapName is the operand's combined trusted CA
	// bundle ConfigMap. It is distinct from the CPO's own
	// trusted-ca-bundle-managed ConfigMap.
	trustedCABundleConfigMapName = "trusted-ca-bundle"
	// oauthServingCertConfigMapName is the operand's copy of the oauth
	// serving cert CA bundle.
	oauthServingCertConfigMapName = "oauth-serving-cert"
	// defaultIngressCertConfigMapName is the operand's copy of the default
	// ingress cert CA bundle.
	defaultIngressCertConfigMapName = "default-ingress-cert"
	// serviceCAConfigMapName is the operand's service CA bundle ConfigMap.
	// It is distinct from the CPO's own service-serving-ca ConfigMap.
	serviceCAConfigMapName = "service-ca"
	// The fixed destinations of the guest-config copies the console-operator
	// syncs into the HCP namespace (see its LogoCopyDestinations and
	// ProviderCAConfigMapName): one per custom-logo slot, plus the OIDC
	// provider CA. Fixed names, so the opt-out cleanup can enumerate them
	// with the operand's own ConfigMaps.
	consoleCustomLogoMastheadConfigMapName      = "console-custom-logo-masthead"
	consoleCustomLogoMastheadDarkConfigMapName  = "console-custom-logo-masthead-dark"
	consoleCustomLogoMastheadLightConfigMapName = "console-custom-logo-masthead-light"
	consoleCustomLogoFaviconConfigMapName       = "console-custom-logo-favicon"
	consoleCustomLogoFaviconDarkConfigMapName   = "console-custom-logo-favicon-dark"
	consoleCustomLogoFaviconLightConfigMapName  = "console-custom-logo-favicon-light"
	consoleOIDCProviderCAConfigMapName          = "console-oidc-provider-ca"
	// sessionSecretName is the operand's browser session secret.
	sessionSecretName = "session-secret"
	// consoleOAuthConfigSecretName is the operand's OAuth client secret.
	consoleOAuthConfigSecretName = "console-oauth-config"
	// consoleCustomServingCertSecretName is the effective custom serving
	// certificate the console-operator carries for the console Route after
	// validating the user-provided source (the staged name is where it
	// validates first). These are the operator's fixed carry names (see the
	// secrets rule in the rendered console-operator Role).
	consoleCustomServingCertSecretName = "console-custom-serving-cert"
	// consoleCustomServingCertStagedSecretName is the staged custom serving
	// certificate the console-operator validates before promoting it to the
	// effective carry name.
	consoleCustomServingCertStagedSecretName = "console-custom-serving-cert-staged"
	// downloadsCustomServingCertSecretName is the effective custom serving
	// certificate the console-operator carries for the CLI downloads Route.
	downloadsCustomServingCertSecretName = "downloads-custom-serving-cert"
	// downloadsCustomServingCertStagedSecretName is the staged custom
	// serving certificate for the CLI downloads Route.
	downloadsCustomServingCertStagedSecretName = "downloads-custom-serving-cert-staged"
)

// ConsoleOperatorManagedCopyAnnotation is the ownership mark the
// console-operator stamps on the custom-certificate carries it writes
// (staged and effective — its only marked copies; the custom-logo and
// OIDC provider CA ConfigMap copies are unmarked fixed-name applies,
// removed by name at opt-out). The constant must stay identical
// to the console-operator's (see its copy sync guard); the CPO uses it to
// delete a carry secret at opt-out only when the console-operator actually
// wrote it, so a foreign object that merely shares a carry's name survives.
const ConsoleOperatorManagedCopyAnnotation = "console.operator.openshift.io/managed-copy"

// ConsoleOperandCustomCertCarrySecrets returns the custom-certificate carry
// Secrets (staged and effective, console and downloads) the console-operator
// writes in the HCP namespace from user-provided certificate sources after
// validation. Unlike the operand's own fixed-name secrets, these are only
// deleted at opt-out when they carry the console-operator's managed-copy
// mark (ConsoleOperatorManagedCopyAnnotation): the mark is the operator's
// ownership signal, and a foreign object that merely shares a carry's name
// carries none — it must not be removed by the CPO.

// ConsoleOperandDeployment returns the console Deployment the
// console-operator creates in the HCP namespace.
func ConsoleOperandDeployment(namespace string) *appsv1.Deployment {
	return &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: ConsoleServiceName, Namespace: namespace},
	}
}

// DownloadsOperandDeployment returns the CLI downloads Deployment the
// console-operator creates in the HCP namespace.
func DownloadsOperandDeployment(namespace string) *appsv1.Deployment {
	return &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: DownloadsServiceName, Namespace: namespace},
	}
}

// ConsoleOperandService returns the console Service the console-operator
// creates in the HCP namespace.
func ConsoleOperandService(namespace string) *corev1.Service {
	return &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{Name: ConsoleServiceName, Namespace: namespace},
	}
}

// DownloadsOperandService returns the CLI downloads Service the
// console-operator creates in the HCP namespace.
func DownloadsOperandService(namespace string) *corev1.Service {
	return &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{Name: DownloadsServiceName, Namespace: namespace},
	}
}

// ConsoleOperandPodDisruptionBudget returns the console PodDisruptionBudget
// the console-operator creates in the HCP namespace.
func ConsoleOperandPodDisruptionBudget(namespace string) *policyv1.PodDisruptionBudget {
	return &policyv1.PodDisruptionBudget{
		ObjectMeta: metav1.ObjectMeta{Name: ConsoleServiceName, Namespace: namespace},
	}
}

// DownloadsOperandPodDisruptionBudget returns the CLI downloads
// PodDisruptionBudget the console-operator creates in the HCP namespace.
func DownloadsOperandPodDisruptionBudget(namespace string) *policyv1.PodDisruptionBudget {
	return &policyv1.PodDisruptionBudget{
		ObjectMeta: metav1.ObjectMeta{Name: DownloadsServiceName, Namespace: namespace},
	}
}

// ConsoleOperandConfigMaps returns the ConfigMaps the console-operator
// operand creates in the HCP namespace by fixed name: its own operand
// ConfigMaps and the fixed destinations of its guest-config copies (the
// per-slot custom-logo names and the OIDC provider CA — fixed names since
// the operator's static-copies round, so they are enumerable and their
// opt-out cleanup rides here with the rest).
func ConsoleOperandConfigMaps(namespace string) []*corev1.ConfigMap {
	names := []string{
		consoleConfigConfigMapName,
		trustedCABundleConfigMapName,
		oauthServingCertConfigMapName,
		defaultIngressCertConfigMapName,
		serviceCAConfigMapName,
		consoleCustomLogoMastheadConfigMapName,
		consoleCustomLogoMastheadDarkConfigMapName,
		consoleCustomLogoMastheadLightConfigMapName,
		consoleCustomLogoFaviconConfigMapName,
		consoleCustomLogoFaviconDarkConfigMapName,
		consoleCustomLogoFaviconLightConfigMapName,
		consoleOIDCProviderCAConfigMapName,
	}
	result := make([]*corev1.ConfigMap, 0, len(names))
	for _, name := range names {
		result = append(result, &corev1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: namespace},
		})
	}
	return result
}

// ConsoleOperandSecrets returns the Secrets the console-operator operand
// owns in the HCP namespace by fixed name and always recreates itself
// (session and OAuth client): they can be removed by name at opt-out. The
// serving certificate secrets are deliberately absent: a user-provided
// spec.console.servingCertSecret secret must never be deleted, and the
// CPO-managed fallback secrets are cleaned up separately (see
// cleanupConsoleOperatorOperands). The custom-certificate carries are
// separate too (see ConsoleOperandCustomCertCarrySecrets): their names can
// be occupied by foreign objects, so they are only deleted when marked.
func ConsoleOperandSecrets(namespace string) []*corev1.Secret {
	names := []string{sessionSecretName, consoleOAuthConfigSecretName}
	result := make([]*corev1.Secret, 0, len(names))
	for _, name := range names {
		result = append(result, &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: namespace},
		})
	}
	return result
}

// ConsoleOperandCustomCertCarrySecrets returns the four custom-certificate
// carry Secrets (see the constants above).
func ConsoleOperandCustomCertCarrySecrets(namespace string) []*corev1.Secret {
	names := []string{
		consoleCustomServingCertSecretName,
		consoleCustomServingCertStagedSecretName,
		downloadsCustomServingCertSecretName,
		downloadsCustomServingCertStagedSecretName,
	}
	result := make([]*corev1.Secret, 0, len(names))
	for _, name := range names {
		result = append(result, &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: namespace},
		})
	}
	return result
}
