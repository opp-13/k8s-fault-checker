/*
Copyright 2025.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// MonitorTargetType은 감사할 K8S 리소스 대상을 정의합니다.
type MonitorTargetType string

const (
	TargetPod        MonitorTargetType = "Pod"
	TargetService    MonitorTargetType = "Service"
	TargetDaemonSet  MonitorTargetType = "DaemonSet"
	TargetDeployment MonitorTargetType = "Deployment"
	TargetKubelet    MonitorTargetType = "Kubelet"
)

// MonitorActionType은 K8S 리소스 대상에 대해 감사할 수 있는 방법을 정의합니다.
type MonitorActionType string

const (
	ActionHTTPHealthCheck    MonitorActionType = "HttpHealthCheck"
	ActionPodStatusCheck     MonitorActionType = "PodStatusCheck"
	ActionKubeletSystemCheck MonitorActionType = "KubeletSystemCheck"
)

// ResponseActionType은 문제 발생 시 처리할 행동입니다.
type ResponseActionType string

const (
	ResponseSlackNotify ResponseActionType = "SlackNotify"
)

// MonitorSpec defines the desired state of Monitor.
type MonitorSpec struct {
	// +kubebuilder:validation:Required
	Name string `json:"name"`

	Namespace     string `json:"namespace,omitempty"`
	LabelSelector string `json:"labelSelector,omitempty"`

	// +kubebuilder:validation:Required
	TargetType MonitorTargetType `json:"targetType"`

	// +kubebuilder:validation:Required
	Action MonitorActionType `json:"action"`

	// +kubebuilder:validation:Required
	ResponseAction ResponseActionType `json:"responseAction"`
}

// MonitorStatus defines the observed state of Monitor.
type MonitorStatus struct {
	// INSERT ADDITIONAL STATUS FIELD - define observed state of cluster
	// Important: Run "make" to regenerate code after modifying this file
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

// Monitor is the Schema for the monitors API.
type Monitor struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   MonitorSpec   `json:"spec,omitempty"`
	Status MonitorStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// MonitorList contains a list of Monitor.
type MonitorList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Monitor `json:"items"`
}

func init() {
	SchemeBuilder.Register(&Monitor{}, &MonitorList{})
}
