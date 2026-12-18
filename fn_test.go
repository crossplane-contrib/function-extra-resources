package main

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/crossplane/crossplane-runtime/v2/pkg/fieldpath"
	"github.com/crossplane/crossplane-runtime/v2/pkg/logging"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/structpb"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/utils/ptr"

	fnv1 "github.com/crossplane/function-sdk-go/proto/v1"
	"github.com/crossplane/function-sdk-go/resource"
	"github.com/crossplane/function-sdk-go/response"

	"github.com/crossplane-contrib/function-extra-resources/input/v1beta1"
)

func TestRunFunction(t *testing.T) {
	type args struct {
		ctx context.Context
		req *fnv1.RunFunctionRequest
	}
	type want struct {
		rsp *fnv1.RunFunctionResponse
		err error
	}

	cases := map[string]struct {
		reason string
		args   args
		want   want
	}{
		"RequestExtraResources": {
			reason: "The Function should request ExtraResources",
			args: args{
				req: &fnv1.RunFunctionRequest{
					Meta: &fnv1.RequestMeta{Tag: "hello"},
					Observed: &fnv1.State{
						Composite: &fnv1.Resource{
							Resource: resource.MustStructJSON(`{
								"apiVersion": "test.crossplane.io/v1alpha1",
								"kind": "XR",
								"metadata": {
									"name": "my-xr"
								},
								"spec": {
									"existingEnvSelectorLabel": "someMoreBar",
									"existingBazLabel": "someMoreBar"
								}
							}`),
						},
					},
					Input: resource.MustStructJSON(`{
						"apiVersion": "extra-resources.fn.crossplane.io/v1beta1",
						"kind": "Input",
						"spec": {
							"extraResources": [
								{	
									"kind": "EnvironmentConfig",
									"apiVersion": "apiextensions.crossplane.io/v1beta1",
									"type": "Reference",
									"into": "obj-0",
									"ref": {	
										"name": "my-env-config"
									}
								},
								{	
									"type": "Reference",
									"kind": "EnvironmentConfig",
									"apiVersion": "apiextensions.crossplane.io/v1beta1",
									"into": "obj-1",
									"ref": {	
										"name": "my-second-env-config"
									}
								},
								{
									"type": "Selector",
									"kind": "EnvironmentConfig",
									"apiVersion": "apiextensions.crossplane.io/v1beta1",
									"into": "obj-2",
									"selector": {
										"matchLabels": [
											{
												"type": "Value",
												"key": "foo",
												"value": "bar"
											}
										]
									}
								},
								{
									"type": "Selector",
									"kind": "EnvironmentConfig",
									"apiVersion": "apiextensions.crossplane.io/v1beta1",
									"into": "obj-3",
									"selector": {
										"matchLabels": [
											{
												"key": "someMoreFoo",
												"valueFromFieldPath": "spec.missingEnvSelectorLabel",
												"fromFieldPathPolicy": "Optional"
											}
										]
									}
								},
								{
									"type": "Selector",
									"kind": "EnvironmentConfig",
									"apiVersion": "apiextensions.crossplane.io/v1beta1",
									"into": "obj-4",
									"selector": {
										"matchLabels": [
											{
												"key": "someMoreFoo",
												"valueFromFieldPath": "spec.existingEnvSelectorLabel",
												"fromFieldPathPolicy": "Required"
											}
										]
									}
								},
								{
									"type": "Reference",
									"kind": "Foo",
									"apiVersion": "test.crossplane.io/v1alpha1",
									"namespace": "my-namespace",
									"into": "obj-5",
									"ref": {
										"name": "my-foo"
									}
								},
								{
									"type": "Selector",
									"kind": "Bar",
									"apiVersion": "test.crossplane.io/v1alpha1",
									"namespace": "my-namespace",
									"into": "obj-6",
									"selector": {
										"matchLabels": [
											{
												"key": "someMoreBar",
												"valueFromFieldPath": "spec.existingBazLabel",
												"fromFieldPathPolicy": "Required"
											}
										]
									}
								}
							]
						}
					}`),
				},
			},
			want: want{
				rsp: &fnv1.RunFunctionResponse{
					Meta:    &fnv1.ResponseMeta{Tag: "hello", Ttl: durationpb.New(response.DefaultTTL)},
					Results: []*fnv1.Result{},
					Requirements: &fnv1.Requirements{
						ExtraResources: map[string]*fnv1.ResourceSelector{
							"obj-0": {
								ApiVersion: "apiextensions.crossplane.io/v1beta1",
								Kind:       "EnvironmentConfig",
								Match: &fnv1.ResourceSelector_MatchName{
									MatchName: "my-env-config",
								},
							},
							"obj-1": {
								ApiVersion: "apiextensions.crossplane.io/v1beta1",
								Kind:       "EnvironmentConfig",
								Match: &fnv1.ResourceSelector_MatchName{
									MatchName: "my-second-env-config",
								},
							},
							"obj-2": {
								ApiVersion: "apiextensions.crossplane.io/v1beta1",
								Kind:       "EnvironmentConfig",
								Match: &fnv1.ResourceSelector_MatchLabels{
									MatchLabels: &fnv1.MatchLabels{
										Labels: map[string]string{
											"foo": "bar",
										},
									},
								},
							},
							//
							// environment-config-3 is not requested because it was optional
							//
							"obj-4": {
								ApiVersion: "apiextensions.crossplane.io/v1beta1",
								Kind:       "EnvironmentConfig",
								Match: &fnv1.ResourceSelector_MatchLabels{
									MatchLabels: &fnv1.MatchLabels{
										Labels: map[string]string{
											"someMoreFoo": "someMoreBar",
										},
									},
								},
							},
							"obj-5": {
								ApiVersion: "test.crossplane.io/v1alpha1",
								Kind:       "Foo",
								Match: &fnv1.ResourceSelector_MatchName{
									MatchName: "my-foo",
								},
								Namespace: new("my-namespace"),
							},
							"obj-6": {
								ApiVersion: "test.crossplane.io/v1alpha1",
								Kind:       "Bar",
								Match: &fnv1.ResourceSelector_MatchLabels{
									MatchLabels: &fnv1.MatchLabels{
										Labels: map[string]string{
											"someMoreBar": "someMoreBar",
										},
									},
								},
								Namespace: new("my-namespace"),
							},
						},
					},
				},
			},
		},
		"RequestEnvironmentConfigsFound": {
			reason: "The Function should request the necessary EnvironmentConfigs even if they are already present in the request",
			args: args{
				req: &fnv1.RunFunctionRequest{
					Meta: &fnv1.RequestMeta{Tag: "hello"},
					Observed: &fnv1.State{
						Composite: &fnv1.Resource{
							Resource: resource.MustStructJSON(`{
								"apiVersion": "test.crossplane.io/v1alpha1",
								"kind": "XR",
								"metadata": {
									"name": "my-xr"
								},
								"spec": {
									"existingEnvSelectorLabel": "someMoreBar"
								}
							}`),
						},
					},
					ExtraResources: map[string]*fnv1.Resources{
						"obj-0": {
							Items: []*fnv1.Resource{
								{
									Resource: resource.MustStructJSON(`{
									"apiVersion": "apiextensions.crossplane.io/v1beta1",
									"kind": "EnvironmentConfig",
									"metadata": {
										"name": "my-env-config"
									},
									"data": {
										"firstKey": "firstVal",
										"secondKey": "secondVal"
									}
								}`),
								},
							},
						},
						"obj-1": {
							Items: []*fnv1.Resource{
								{
									Resource: resource.MustStructJSON(`{
									"apiVersion": "apiextensions.crossplane.io/v1beta1",
									"kind": "EnvironmentConfig",
									"metadata": {
										"name": "my-second-env-config"
									},
									"data": {
										"secondKey": "secondVal-ok",
										"thirdKey": "thirdVal"
									}
								}`),
								},
							},
						},
						"obj-2": {
							Items: []*fnv1.Resource{
								{
									Resource: resource.MustStructJSON(`{
									"apiVersion": "apiextensions.crossplane.io/v1beta1",
									"kind": "EnvironmentConfig",
									"metadata": {
										"name": "my-third-env-config-b"
									},
									"data": {
										"fourthKey": "fourthVal-b"
									}
								}`),
								},
								{
									Resource: resource.MustStructJSON(`{
									"apiVersion": "apiextensions.crossplane.io/v1beta1",
									"kind": "EnvironmentConfig",
									"metadata": {
										"name": "my-third-env-config-a"
									},
									"data": {
										"fourthKey": "fourthVal-a"
									}
								}`),
								},
							},
						},
						"obj-3": {
							Items: []*fnv1.Resource{
								{
									Resource: resource.MustStructJSON(`{
									"apiVersion": "apiextensions.crossplane.io/v1beta1",
									"kind": "EnvironmentConfig",
									"metadata": {
										"name": "my-third-env-config"
									},
									"data": {
										"fifthKey": "fifthVal"
									}
								}`),
								},
							},
						},
						"obj-4": {
							Items: []*fnv1.Resource{
								{
									Resource: resource.MustStructJSON(`{
									"apiVersion": "apiextensions.crossplane.io/v1beta1",
									"kind": "EnvironmentConfig",
									"metadata": {
										"name": "my-fourth-env-config"
									},
									"data": {
										"sixthKey": "sixthVal"
									}
								}`),
								},
							},
						},
					},
					Input: resource.MustStructJSON(`{
						"apiVersion": "extra-resources.fn.crossplane.io/v1beta1",
						"kind": "Input",
						"spec": {
							"extraResources": [
								{
									"type": "Reference",
									"into": "obj-0",
									"kind": "EnvironmentConfig",
									"apiVersion": "apiextensions.crossplane.io/v1beta1",
									"ref": {
										"name": "my-env-config"
									}
								},
								{
									"type": "Reference",
									"into": "obj-1",
									"kind": "EnvironmentConfig",
									"apiVersion": "apiextensions.crossplane.io/v1beta1",
									"ref": {
										"name": "my-second-env-config"
									}
								},
								{
									"type": "Selector",
									"into": "obj-2",
									"kind": "EnvironmentConfig",
									"apiVersion": "apiextensions.crossplane.io/v1beta1",
									"selector": {
										"matchLabels": [
											{
												"type": "Value",
												"key": "foo",
												"value": "bar"
											}
										]
									}
								},
								{
									"type": "Selector",
									"into": "obj-3",
									"kind": "EnvironmentConfig",
									"apiVersion": "apiextensions.crossplane.io/v1beta1",
									"selector": {
										"matchLabels": [
											{
												"key": "someMoreFoo",
												"valueFromFieldPath": "spec.missingEnvSelectorLabel",
												"fromFieldPathPolicy": "Optional"
											}
										]
									}
								},
								{
									"type": "Selector",
									"into": "obj-4",
									"apiVersion": "apiextensions.crossplane.io/v1beta1",
									"kind": "EnvironmentConfig",
									"selector": {
										"matchLabels": [
											{
												"key": "someMoreFoo",
												"valueFromFieldPath": "spec.existingEnvSelectorLabel",
												"fromFieldPathPolicy": "Required"
											}
										]
									}
								}
							]
						}
					}`),
				},
			},
			want: want{
				rsp: &fnv1.RunFunctionResponse{
					Meta:    &fnv1.ResponseMeta{Tag: "hello", Ttl: durationpb.New(response.DefaultTTL)},
					Results: []*fnv1.Result{},
					Requirements: &fnv1.Requirements{
						ExtraResources: map[string]*fnv1.ResourceSelector{
							"obj-0": {
								ApiVersion: "apiextensions.crossplane.io/v1beta1",
								Kind:       "EnvironmentConfig",
								Match: &fnv1.ResourceSelector_MatchName{
									MatchName: "my-env-config",
								},
							},
							"obj-1": {
								ApiVersion: "apiextensions.crossplane.io/v1beta1",
								Kind:       "EnvironmentConfig",
								Match: &fnv1.ResourceSelector_MatchName{
									MatchName: "my-second-env-config",
								},
							},
							"obj-2": {
								ApiVersion: "apiextensions.crossplane.io/v1beta1",
								Kind:       "EnvironmentConfig",
								Match: &fnv1.ResourceSelector_MatchLabels{
									MatchLabels: &fnv1.MatchLabels{
										Labels: map[string]string{
											"foo": "bar",
										},
									},
								},
							},
							// environment-config-3 is not requested because it was optional
							"obj-4": {
								ApiVersion: "apiextensions.crossplane.io/v1beta1",
								Kind:       "EnvironmentConfig",
								Match: &fnv1.ResourceSelector_MatchLabels{
									MatchLabels: &fnv1.MatchLabels{
										Labels: map[string]string{
											"someMoreFoo": "someMoreBar",
										},
									},
								},
							},
						},
					},
					Context: &structpb.Struct{
						Fields: map[string]*structpb.Value{
							v1beta1.FunctionContextKeyExtraResources: structpb.NewStructValue(resource.MustStructJSON(`{
									"obj-0": [
        							    {
        							        "apiVersion": "apiextensions.crossplane.io/v1beta1",
        							        "data": {
        							            "firstKey": "firstVal",
        							            "secondKey": "secondVal"
        							        },
        							        "kind": "EnvironmentConfig",
        							        "metadata": {
        							            "name": "my-env-config"
        							        }
        							    }
        							],
        							"obj-1": [
        							    {
        							        "apiVersion": "apiextensions.crossplane.io/v1beta1",
        							        "data": {
        							            "secondKey": "secondVal-ok",
        							            "thirdKey": "thirdVal"
        							        },
        							        "kind": "EnvironmentConfig",
        							        "metadata": {
        							            "name": "my-second-env-config"
        							        }
        							    }
        							],
        							"obj-2": [
        							    {
        							        "apiVersion": "apiextensions.crossplane.io/v1beta1",
        							        "data": {
        							            "fourthKey": "fourthVal-a"
        							        },
        							        "kind": "EnvironmentConfig",
        							        "metadata": {
        							            "name": "my-third-env-config-a"
        							        }
        							    },
        							    {
        							        "apiVersion": "apiextensions.crossplane.io/v1beta1",
        							        "data": {
        							            "fourthKey": "fourthVal-b"
        							        },
        							        "kind": "EnvironmentConfig",
        							        "metadata": {
        							            "name": "my-third-env-config-b"
        							        }
        							    }
        							],
        							"obj-3": [
        							    {
        							        "apiVersion": "apiextensions.crossplane.io/v1beta1",
        							        "data": {
        							            "fifthKey": "fifthVal"
        							        },
        							        "kind": "EnvironmentConfig",
        							        "metadata": {
        							            "name": "my-third-env-config"
        							        }
        							    }
        							],
        							"obj-4": [
        							    {
        							        "apiVersion": "apiextensions.crossplane.io/v1beta1",
        							        "data": {
        							            "sixthKey": "sixthVal"
        							        },
        							        "kind": "EnvironmentConfig",
        							        "metadata": {
        							            "name": "my-fourth-env-config"
        							        }
        							    }
        							]
							}`)),
						},
					},
				},
			},
		},
		"RequestEnvironmentConfigsNotFoundRequired": {
			reason: "The Function should return fatal if a required EnvironmentConfig is not found",
			args: args{
				req: &fnv1.RunFunctionRequest{
					Meta: &fnv1.RequestMeta{Tag: "hello"},
					Observed: &fnv1.State{
						Composite: &fnv1.Resource{
							Resource: resource.MustStructJSON(`{
								"apiVersion": "test.crossplane.io/v1alpha1",
								"kind": "XR",
								"metadata": {
									"name": "my-xr"
								}
							}`),
						},
					},
					ExtraResources: map[string]*fnv1.Resources{
						"environment-config-0": {
							Items: []*fnv1.Resource{},
						},
					},
					Input: resource.MustStructJSON(`{
						"apiVersion": "extra-resources.fn.crossplane.io/v1beta1",
						"kind": "Input",
						"spec": {
							"extraResources": [
								{	
									"type": "Reference",
									"into": "obj-0",
									"kind": "EnvironmentConfig",
									"apiVersion": "apiextensions.crossplane.io/v1beta1",
									"ref": {
										"name": "my-env-config"
									}
								}
							]
						}
					}`),
				},
			},
			want: want{
				rsp: &fnv1.RunFunctionResponse{
					Meta: &fnv1.ResponseMeta{Tag: "hello", Ttl: durationpb.New(response.DefaultTTL)},
					Results: []*fnv1.Result{
						{
							Severity: fnv1.Severity_SEVERITY_FATAL,
							Target:   fnv1.Target_TARGET_COMPOSITE.Enum(),
						},
					},
					Requirements: &fnv1.Requirements{
						ExtraResources: map[string]*fnv1.ResourceSelector{
							"obj-0": {
								ApiVersion: "apiextensions.crossplane.io/v1beta1",
								Kind:       "EnvironmentConfig",
								Match: &fnv1.ResourceSelector_MatchName{
									MatchName: "my-env-config",
								},
							},
						},
					},
				},
			},
		},
		"CustomTTLOnRequirements": {
			reason: "The Function should return spec.ttl as the response TTL when it only requests extra resources.",
			args: args{
				req: &fnv1.RunFunctionRequest{
					Meta: &fnv1.RequestMeta{Tag: "hello"},
					Observed: &fnv1.State{
						Composite: &fnv1.Resource{
							Resource: resource.MustStructJSON(`{
								"apiVersion": "test.crossplane.io/v1alpha1",
								"kind": "XR",
								"metadata": {
									"name": "my-xr"
								}
							}`),
						},
					},
					Input: resource.MustStructJSON(`{
						"apiVersion": "extra-resources.fn.crossplane.io/v1beta1",
						"kind": "Input",
						"spec": {
							"ttl": "15m",
							"extraResources": [
								{
									"type": "Reference",
									"into": "cm",
									"kind": "ConfigMap",
									"apiVersion": "v1",
									"ref": {
										"name": "my-config"
									}
								}
							]
						}
					}`),
				},
			},
			want: want{
				rsp: &fnv1.RunFunctionResponse{
					Meta: &fnv1.ResponseMeta{Tag: "hello", Ttl: durationpb.New(15 * time.Minute)},
					Requirements: &fnv1.Requirements{
						ExtraResources: map[string]*fnv1.ResourceSelector{
							"cm": {
								ApiVersion: "v1",
								Kind:       "ConfigMap",
								Match: &fnv1.ResourceSelector_MatchName{
									MatchName: "my-config",
								},
							},
						},
					},
				},
			},
		},
		"CustomTTLOnResolvedResources": {
			reason: "The Function should return spec.ttl as the response TTL once the extra resources are resolved.",
			args: args{
				req: &fnv1.RunFunctionRequest{
					Meta: &fnv1.RequestMeta{Tag: "hello"},
					Observed: &fnv1.State{
						Composite: &fnv1.Resource{
							Resource: resource.MustStructJSON(`{
								"apiVersion": "test.crossplane.io/v1alpha1",
								"kind": "XR",
								"metadata": {
									"name": "my-xr"
								}
							}`),
						},
					},
					ExtraResources: map[string]*fnv1.Resources{
						"cm": {
							Items: []*fnv1.Resource{
								{
									Resource: resource.MustStructJSON(`{
										"apiVersion": "v1",
										"kind": "ConfigMap",
										"metadata": {
											"name": "my-config"
										},
										"data": {
											"key": "value"
										}
									}`),
								},
							},
						},
					},
					Input: resource.MustStructJSON(`{
						"apiVersion": "extra-resources.fn.crossplane.io/v1beta1",
						"kind": "Input",
						"spec": {
							"ttl": "15m",
							"extraResources": [
								{
									"type": "Reference",
									"into": "cm",
									"kind": "ConfigMap",
									"apiVersion": "v1",
									"ref": {
										"name": "my-config"
									}
								}
							]
						}
					}`),
				},
			},
			want: want{
				rsp: &fnv1.RunFunctionResponse{
					Meta: &fnv1.ResponseMeta{Tag: "hello", Ttl: durationpb.New(15 * time.Minute)},
					Requirements: &fnv1.Requirements{
						ExtraResources: map[string]*fnv1.ResourceSelector{
							"cm": {
								ApiVersion: "v1",
								Kind:       "ConfigMap",
								Match: &fnv1.ResourceSelector_MatchName{
									MatchName: "my-config",
								},
							},
						},
					},
					Context: &structpb.Struct{
						Fields: map[string]*structpb.Value{
							v1beta1.FunctionContextKeyExtraResources: structpb.NewStructValue(&structpb.Struct{
								Fields: map[string]*structpb.Value{
									"cm": structpb.NewListValue(&structpb.ListValue{
										Values: []*structpb.Value{
											structpb.NewStructValue(resource.MustStructJSON(`{
												"apiVersion": "v1",
												"kind": "ConfigMap",
												"metadata": {
													"name": "my-config"
												},
												"data": {
													"key": "value"
												}
											}`)),
										},
									}),
								},
							}),
						},
					},
				},
			},
		},
		"ZeroTTL": {
			reason: "The Function should return a zero TTL when spec.ttl is 0s, which Crossplane ignores when it picks the pipeline TTL.",
			args: args{
				req: &fnv1.RunFunctionRequest{
					Meta: &fnv1.RequestMeta{Tag: "hello"},
					Observed: &fnv1.State{
						Composite: &fnv1.Resource{
							Resource: resource.MustStructJSON(`{
								"apiVersion": "test.crossplane.io/v1alpha1",
								"kind": "XR",
								"metadata": {
									"name": "my-xr"
								}
							}`),
						},
					},
					Input: resource.MustStructJSON(`{
						"apiVersion": "extra-resources.fn.crossplane.io/v1beta1",
						"kind": "Input",
						"spec": {
							"ttl": "0s",
							"extraResources": [
								{
									"type": "Reference",
									"into": "cm",
									"kind": "ConfigMap",
									"apiVersion": "v1",
									"ref": {
										"name": "my-config"
									}
								}
							]
						}
					}`),
				},
			},
			want: want{
				rsp: &fnv1.RunFunctionResponse{
					Meta: &fnv1.ResponseMeta{Tag: "hello", Ttl: durationpb.New(0)},
					Requirements: &fnv1.Requirements{
						ExtraResources: map[string]*fnv1.ResourceSelector{
							"cm": {
								ApiVersion: "v1",
								Kind:       "ConfigMap",
								Match: &fnv1.ResourceSelector_MatchName{
									MatchName: "my-config",
								},
							},
						},
					},
				},
			},
		},
		"InvalidTTL": {
			reason: "The Function should return fatal and request nothing if spec.ttl is not a duration.",
			args: args{
				req: &fnv1.RunFunctionRequest{
					Meta: &fnv1.RequestMeta{Tag: "hello"},
					Observed: &fnv1.State{
						Composite: &fnv1.Resource{
							Resource: resource.MustStructJSON(`{
								"apiVersion": "test.crossplane.io/v1alpha1",
								"kind": "XR",
								"metadata": {
									"name": "my-xr"
								}
							}`),
						},
					},
					Input: resource.MustStructJSON(`{
						"apiVersion": "extra-resources.fn.crossplane.io/v1beta1",
						"kind": "Input",
						"spec": {
							"ttl": "soon",
							"extraResources": [
								{
									"type": "Reference",
									"into": "cm",
									"kind": "ConfigMap",
									"apiVersion": "v1",
									"ref": {
										"name": "my-config"
									}
								}
							]
						}
					}`),
				},
			},
			want: want{
				rsp: &fnv1.RunFunctionResponse{
					Meta: &fnv1.ResponseMeta{Tag: "hello", Ttl: durationpb.New(response.DefaultTTL)},
					Results: []*fnv1.Result{
						{
							Severity: fnv1.Severity_SEVERITY_FATAL,
							Target:   fnv1.Target_TARGET_COMPOSITE.Enum(),
						},
					},
				},
			},
		},
		"IgnoresRequiredResources": {
			reason: "The Function should ignore the v2-only RequiredResources field and only read the legacy ExtraResources one.",
			args: args{
				req: &fnv1.RunFunctionRequest{
					Meta: &fnv1.RequestMeta{Tag: "hello"},
					Observed: &fnv1.State{
						Composite: &fnv1.Resource{
							Resource: resource.MustStructJSON(`{
								"apiVersion": "test.crossplane.io/v1alpha1",
								"kind": "XR",
								"metadata": {
									"name": "my-xr"
								}
							}`),
						},
					},
					RequiredResources: map[string]*fnv1.Resources{
						"obj-0": {
							Items: []*fnv1.Resource{
								{
									Resource: resource.MustStructJSON(`{
										"apiVersion": "apiextensions.crossplane.io/v1beta1",
										"kind": "EnvironmentConfig",
										"metadata": {
											"name": "my-env-config"
										}
									}`),
								},
							},
						},
					},
					Input: resource.MustStructJSON(`{
						"apiVersion": "extra-resources.fn.crossplane.io/v1beta1",
						"kind": "Input",
						"spec": {
							"extraResources": [
								{
									"type": "Reference",
									"into": "obj-0",
									"kind": "EnvironmentConfig",
									"apiVersion": "apiextensions.crossplane.io/v1beta1",
									"ref": {
										"name": "my-env-config"
									}
								}
							]
						}
					}`),
				},
			},
			want: want{
				rsp: &fnv1.RunFunctionResponse{
					Meta: &fnv1.ResponseMeta{Tag: "hello", Ttl: durationpb.New(response.DefaultTTL)},
					Requirements: &fnv1.Requirements{
						ExtraResources: map[string]*fnv1.ResourceSelector{
							"obj-0": {
								ApiVersion: "apiextensions.crossplane.io/v1beta1",
								Kind:       "EnvironmentConfig",
								Match: &fnv1.ResourceSelector_MatchName{
									MatchName: "my-env-config",
								},
							},
						},
					},
				},
			},
		},
		"CustomContextKey": {
			reason: "The Function should put resolved extra resources into custom context key when specified.",
			args: args{
				req: &fnv1.RunFunctionRequest{
					Meta: &fnv1.RequestMeta{Tag: "hello"},
					Observed: &fnv1.State{
						Composite: &fnv1.Resource{
							Resource: resource.MustStructJSON(`{
								"apiVersion": "test.crossplane.io/v1alpha1",
								"kind": "XR",
								"metadata": {
									"name": "my-xr"
								}
							}`),
						},
					},
					ExtraResources: map[string]*fnv1.Resources{
						"obj-0": {
							Items: []*fnv1.Resource{
								{
									Resource: resource.MustStructJSON(`{
									"apiVersion": "apiextensions.crossplane.io/v1beta1",
									"kind": "EnvironmentConfig",
									"metadata": {
										"name": "my-env-config"
									}
								}`),
								},
							},
						},
					},
					Input: resource.MustStructJSON(`{
						"apiVersion": "extra-resources.fn.crossplane.io/v1beta1",
						"kind": "Input",
						"spec": {
							"context": {
								"key": "apiextensions.crossplane.io/environment"
							},
							"extraResources": [
								{
									"kind": "EnvironmentConfig",
									"apiVersion": "apiextensions.crossplane.io/v1beta1",
									"type": "Reference",
									"into": "obj-0",
									"ref": {	
										"name": "my-env-config"
									}
								}
							]
						}
					}`),
				},
			},
			want: want{
				rsp: &fnv1.RunFunctionResponse{
					Meta:    &fnv1.ResponseMeta{Tag: "hello", Ttl: durationpb.New(response.DefaultTTL)},
					Results: []*fnv1.Result{},
					Requirements: &fnv1.Requirements{
						ExtraResources: map[string]*fnv1.ResourceSelector{
							"obj-0": {
								ApiVersion: "apiextensions.crossplane.io/v1beta1",
								Kind:       "EnvironmentConfig",
								Match: &fnv1.ResourceSelector_MatchName{
									MatchName: "my-env-config",
								},
							},
						},
					},
					Context: &structpb.Struct{
						Fields: map[string]*structpb.Value{
							"apiextensions.crossplane.io/environment": structpb.NewStructValue(resource.MustStructJSON(`{
								"obj-0": [
									{
										"apiVersion": "apiextensions.crossplane.io/v1beta1",
										"kind": "EnvironmentConfig",
										"metadata": {
											"name": "my-env-config"
										}
									}
								]
							}`)),
						},
					},
				},
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			f := &Function{log: logging.NewNopLogger()}
			rsp, err := f.RunFunction(tc.args.ctx, tc.args.req)

			diff := cmp.Diff(tc.want.rsp, rsp, cmpopts.AcyclicTransformer("toJsonWithoutResultMessages", func(r *fnv1.RunFunctionResponse) []byte {
				// We don't care about messages.
				// cmptopts.IgnoreField wasn't working with protocmp.Transform
				// We can't split this to another transformer as
				// transformers are applied not in order but as soon as they
				// match the type, which are walked from the root (RunFunctionResponse).
				for _, result := range r.GetResults() {
					result.Message = ""
				}
				out, err := protojson.Marshal(r)
				if err != nil {
					t.Fatalf("cannot marshal %T to JSON: %s", r, err)
				}
				return out
			}))
			if diff != "" {
				t.Errorf("%s\nf.RunFunction(...): -want rsp, +got rsp:\n%s", tc.reason, diff)
			}

			if diff := cmp.Diff(tc.want.err, err, cmpopts.EquateErrors()); diff != "" {
				t.Errorf("%s\nf.RunFunction(...): -want err, +got err:\n%s", tc.reason, diff)
			}
		})
	}
}

func resourceWithFieldPathValue(path string, value any) resource.Required {
	u := unstructured.Unstructured{
		Object: map[string]any{},
	}
	err := fieldpath.Pave(u.Object).SetValue(path, value)
	if err != nil {
		panic(err)
	}
	return resource.Required{
		Resource: &u,
	}
}

func TestVerifyAndSortExtras(t *testing.T) {
	nsResource := func(ns, name string) resource.Required {
		return resource.Required{
			Resource: &unstructured.Unstructured{
				Object: map[string]any{
					"apiVersion": "example.org/v1",
					"kind":       "Thing",
					"metadata":   map[string]any{"name": name, "namespace": ns},
				},
			},
		}
	}

	clusterResource := func(name string) resource.Required {
		return resource.Required{
			Resource: &unstructured.Unstructured{
				Object: map[string]any{
					"apiVersion": "example.org/v1",
					"kind":       "Thing",
					"metadata":   map[string]any{"name": name},
				},
			},
		}
	}

	cases := map[string]struct {
		reason    string
		in        *v1beta1.Input
		extra     map[string][]resource.Required
		wantNames []string
		wantErr   string
	}{
		"SelectorNamespaceFilter": {
			reason: "A namespace on a Selector drops resources from other namespaces before counting.",
			in: &v1beta1.Input{Spec: v1beta1.InputSpec{ExtraResources: []v1beta1.ResourceSource{{
				Type:      v1beta1.ResourceSourceTypeSelector,
				Into:      "objs",
				Namespace: new("ns-a"),
				Selector:  &v1beta1.ResourceSourceSelector{},
			}}}},
			extra:     map[string][]resource.Required{"objs": {nsResource("ns-a", "keep"), nsResource("ns-b", "drop")}},
			wantNames: []string{"keep"},
		},
		"SelectorNamespaceFilterAppliesBeforeMinMatch": {
			reason: "Resources dropped by the namespace filter do not count towards minMatch.",
			in: &v1beta1.Input{Spec: v1beta1.InputSpec{ExtraResources: []v1beta1.ResourceSource{{
				Type:      v1beta1.ResourceSourceTypeSelector,
				Into:      "objs",
				Namespace: new("ns-a"),
				Selector:  &v1beta1.ResourceSourceSelector{MinMatch: ptr.To[uint64](2)},
			}}}},
			extra:   map[string][]resource.Required{"objs": {nsResource("ns-a", "keep"), nsResource("ns-b", "drop")}},
			wantErr: `expected at least 2 extra resources "objs", got 1`,
		},
		"SelectorNamespaceFilterAppliesBeforeSortAndMaxMatch": {
			reason: "The namespace filter runs before sorting and truncation, so maxMatch selects from the in-namespace resources only.",
			in: &v1beta1.Input{Spec: v1beta1.InputSpec{ExtraResources: []v1beta1.ResourceSource{{
				Type:      v1beta1.ResourceSourceTypeSelector,
				Into:      "objs",
				Namespace: new("ns-a"),
				Selector: &v1beta1.ResourceSourceSelector{
					MaxMatch:        ptr.To[uint64](2),
					SortByFieldPath: "metadata.name",
				},
			}}}},
			extra: map[string][]resource.Required{"objs": {
				nsResource("ns-a", "c"),
				nsResource("ns-b", "a"),
				nsResource("ns-a", "b"),
				nsResource("ns-a", "a"),
			}},
			wantNames: []string{"a", "b"},
		},
		"SelectorNamespaceOnClusterScopedKind": {
			reason: "Cluster-scoped resources have an empty namespace, so setting one selects nothing rather than everything.",
			in: &v1beta1.Input{Spec: v1beta1.InputSpec{ExtraResources: []v1beta1.ResourceSource{{
				Type:      v1beta1.ResourceSourceTypeSelector,
				Into:      "objs",
				Namespace: new("ns-a"),
				Selector:  &v1beta1.ResourceSourceSelector{MinMatch: ptr.To[uint64](1)},
			}}}},
			extra:   map[string][]resource.Required{"objs": {clusterResource("env-a"), clusterResource("env-b")}},
			wantErr: `expected at least 1 extra resources "objs", got 0`,
		},
		"SelectorEmptyNamespaceKeepsClusterScoped": {
			reason: "An empty namespace is not the same as an unset one: it matches the empty namespace of cluster-scoped resources.",
			in: &v1beta1.Input{Spec: v1beta1.InputSpec{ExtraResources: []v1beta1.ResourceSource{{
				Type:      v1beta1.ResourceSourceTypeSelector,
				Into:      "objs",
				Namespace: new(""),
				Selector:  &v1beta1.ResourceSourceSelector{},
			}}}},
			extra:     map[string][]resource.Required{"objs": {clusterResource("cluster-scoped"), nsResource("ns-a", "namespaced")}},
			wantNames: []string{"cluster-scoped"},
		},
		"ReferenceNamespaceHint": {
			reason: "A Reference that set a namespace but resolved nothing returns a namespace hint.",
			in: &v1beta1.Input{Spec: v1beta1.InputSpec{ExtraResources: []v1beta1.ResourceSource{{
				Type:      v1beta1.ResourceSourceTypeReference,
				Into:      "obj",
				Namespace: new("ns-a"),
				Ref:       &v1beta1.ResourceSourceReference{Name: "missing"},
			}}}},
			extra:   map[string][]resource.Required{"obj": {}},
			wantErr: `required extra resource "obj" not found in namespace "ns-a"`,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := verifyAndSortExtras(tc.in, tc.extra)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("%s\nwant error containing %q, got: %v", tc.reason, tc.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("%s\nunexpected error: %v", tc.reason, err)
			}
			var gotNames []string
			for _, o := range got["objs"].([]any) {
				md := o.(map[string]any)["metadata"].(map[string]any)
				gotNames = append(gotNames, md["name"].(string))
			}
			if diff := cmp.Diff(tc.wantNames, gotNames); diff != "" {
				t.Errorf("%s\n-want +got:\n%s", tc.reason, diff)
			}
		})
	}
}

func TestSortExtrasByFieldPath(t *testing.T) {
	type args struct {
		extras []resource.Required
		path   string
	}
	type want struct {
		extras []resource.Required
		err    error
	}

	cases := map[string]struct {
		reason string
		args   args
		want   want
	}{
		"SortByString": {
			reason: "The Function should sort the Extras by the string value at the specified field path",
			args: args{
				extras: []resource.Required{
					resourceWithFieldPathValue("metadata.name", "c"),
					resourceWithFieldPathValue("metadata.name", "a"),
					resourceWithFieldPathValue("metadata.name", "b"),
				},
				path: "metadata.name",
			},
			want: want{
				extras: []resource.Required{
					resourceWithFieldPathValue("metadata.name", "a"),
					resourceWithFieldPathValue("metadata.name", "b"),
					resourceWithFieldPathValue("metadata.name", "c"),
				},
			},
		},
		"SortByInt": {
			reason: "The Function should sort the Extras by the int value at the specified field path",
			args: args{
				extras: []resource.Required{
					resourceWithFieldPathValue("data.someInt", 3),
					resourceWithFieldPathValue("data.someInt", 1),
					resourceWithFieldPathValue("data.someInt", 2),
				},
				path: "data.someInt",
			},
			want: want{
				extras: []resource.Required{
					resourceWithFieldPathValue("data.someInt", 1),
					resourceWithFieldPathValue("data.someInt", 2),
					resourceWithFieldPathValue("data.someInt", 3),
				},
			},
		},
		"SortByFloat": {
			reason: "The Function should sort the Extras by the float value at the specified field path",
			args: args{
				extras: []resource.Required{
					resourceWithFieldPathValue("data.someFloat", 1.3),
					resourceWithFieldPathValue("data.someFloat", 1.1),
					resourceWithFieldPathValue("data.someFloat", 1.2),
					resourceWithFieldPathValue("data.someFloat", 1.4),
				},
				path: "data.someFloat",
			},
			want: want{
				extras: []resource.Required{
					resourceWithFieldPathValue("data.someFloat", 1.1),
					resourceWithFieldPathValue("data.someFloat", 1.2),
					resourceWithFieldPathValue("data.someFloat", 1.3),
					resourceWithFieldPathValue("data.someFloat", 1.4),
				},
			},
		},
		"InconsistentTypeSortByInt": {
			reason: "The Function should sort the Extras by the int value at the specified field path",
			args: args{
				extras: []resource.Required{
					resourceWithFieldPathValue("data.someInt", 3),
					resourceWithFieldPathValue("data.someInt", 1),
					resourceWithFieldPathValue("data.someInt", "2"),
				},
				path: "data.someInt",
			},
			want: want{
				err: cmpopts.AnyError,
			},
		},
		"EmptyPath": {
			reason: "The Function should return an error if the path is empty",
			args: args{
				extras: []resource.Required{
					resourceWithFieldPathValue("metadata.name", "c"),
					resourceWithFieldPathValue("metadata.name", "a"),
					resourceWithFieldPathValue("metadata.name", "b"),
				},
				path: "",
			},
			want: want{
				err: cmpopts.AnyError,
			},
		},
		"InvalidPathAll": {
			reason: "The Function should return no error if the path is invalid for all resources",
			args: args{
				extras: []resource.Required{
					resourceWithFieldPathValue("metadata.name", "c"),
					resourceWithFieldPathValue("metadata.name", "a"),
					resourceWithFieldPathValue("metadata.name", "b"),
				},
				path: "metadata.invalid",
			},
			want: want{
				extras: []resource.Required{
					resourceWithFieldPathValue("metadata.name", "c"),
					resourceWithFieldPathValue("metadata.name", "a"),
					resourceWithFieldPathValue("metadata.name", "b"),
				},
			},
		},
		"InvalidPathSome": {
			reason: "The Function should return no error if the path is invalid for some resources, just use the rest of the resources zero value",
			args: args{
				extras: []resource.Required{
					resourceWithFieldPathValue("metadata.name", "c"),
					resourceWithFieldPathValue("metadata.invalid", "a"),
					resourceWithFieldPathValue("metadata.name", "b"),
				},
				path: "metadata.name",
			},
			want: want{
				extras: []resource.Required{
					resourceWithFieldPathValue("metadata.invalid", "a"),
					resourceWithFieldPathValue("metadata.name", "b"),
					resourceWithFieldPathValue("metadata.name", "c"),
				},
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got := sortExtrasByFieldPath(tc.args.extras, tc.args.path)
			if diff := cmp.Diff(tc.want.err, got, cmpopts.EquateErrors()); diff != "" {
				t.Errorf("%s\n(...): -want err, +got err:\n%s", tc.reason, diff)
			}
			if tc.want.err != nil {
				return
			}
			if diff := cmp.Diff(tc.want.extras, tc.args.extras); diff != "" {
				t.Errorf("%s\n(...): -want, +got:\n%s", tc.reason, diff)
			}
		})
	}
}
