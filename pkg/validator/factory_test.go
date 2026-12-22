package validator

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/openapi"
	"sigs.k8s.io/kubectl-validate/pkg/openapiclient"
	"sigs.k8s.io/yaml"
)

func TestValidatorFactory_TestPatcher(t *testing.T) {
	tests := []struct {
		name   string
		file   string
		client openapi.Client
		want   *unstructured.Unstructured
	}{
		{
			name:   "configmap",
			file:   "../../testcases/manifests/configmap.yaml",
			client: openapiclient.NewHardcodedBuiltins("1.27"),
			want: &unstructured.Unstructured{
				Object: map[string]any{
					"apiVersion": "v1",
					"kind":       "ConfigMap",
					"metadata": map[string]any{
						"name":       "myapp",
						"finalizers": []any{"finalizers.compute.linkedin.com"},
					},
					"data": map[string]any{
						"key": "value",
					},
				},
			},
		},
		{
			name:   "cronjob_crd",
			file:   "./testdata/cronjob.yaml",
			client: openapiclient.NewLocalCRDFiles(os.DirFS("./testdata/crds/")),
			want: &unstructured.Unstructured{
				Object: map[string]any{
					"apiVersion": "batch.tutorial.kubebuilder.io/v1",
					"kind":       "CronJob",
					"metadata": map[string]any{
						"name": "cronjob-sample",
						"labels": map[string]any{
							"app.kubernetes.io/name":       "cronjob",
							"app.kubernetes.io/instance":   "cronjob-sample",
							"app.kubernetes.io/part-of":    "project",
							"app.kubernetes.io/managed-by": "kustomize",
							"app.kubernetes.io/created-by": "project",
						},
					},
					"spec": map[string]any{
						"schedule":                "*/1 * * * *",
						"startingDeadlineSeconds": int64(60),
						"concurrencyPolicy":       "Allow",
						"jobTemplate": map[string]any{
							"spec": map[string]any{
								"template": map[string]any{
									"spec": map[string]any{
										"restartPolicy": "OnFailure",
										"containers": []any{
											map[string]any{
												"name":  "hello",
												"image": "busybox",
												"args": []any{
													"/bin/sh",
													"-c",
													"date; echo Hello from the Kubernetes cluster",
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			document, err := os.ReadFile(tt.file)
			assert.NoError(t, err)
			var metadata metav1.TypeMeta
			assert.NoError(t, yaml.Unmarshal(document, &metadata))
			gvk := metadata.GetObjectKind().GroupVersionKind()
			assert.False(t, gvk.Empty())
			factory, err := New(tt.client)
			assert.NoError(t, err)
			assert.NotNil(t, factory)
			validator, err := factory.infoForGVK(gvk)
			assert.NoError(t, err)
			decoder, err := validator.Decoder(gvk)
			assert.NoError(t, err)
			info, ok := runtime.SerializerInfoForMediaType(decoder.SupportedMediaTypes(), runtime.ContentTypeYAML)
			assert.True(t, ok)
			var untyped unstructured.Unstructured
			_, _, err = decoder.DecoderToVersion(info.StrictSerializer, gvk.GroupVersion()).Decode(document, &gvk, &untyped)
			assert.NoError(t, err)
			res := validator.SchemaValidator().Validate(untyped.Object)
			assert.Empty(t, res.Errors)
			assert.Equal(t, tt.want, &untyped)
		})
	}
}
