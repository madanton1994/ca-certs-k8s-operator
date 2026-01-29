/*
Copyright 2024.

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

package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// NodeCaCertsSpec defines the desired state of NodeCaCerts
type NodeCaCertsSpec struct {
	// INSERT ADDITIONAL SPEC FIELDS - desired state of cluster
	// Important: Run "make" to regenerate code after modifying this file

	// Foo is an example field of NodeCaCerts. Edit nodecacerts_types.go to remove/update
	Image string `json:"image,omitempty"`
	Size  int    `json:"size"`
}

// NodeCaCertsStatus defines the observed state of NodeCaCerts
type NodeCaCertsStatus struct {
	Wanted     int    `json:"wanted"`
	Created    int    `json:"created"`
	ChangeTime string `json:"change_time,omitempty"`
	// INSERT ADDITIONAL STATUS FIELD - define observed state of cluster
	// Important: Run "make" to regenerate code after modifying this file
}

//+kubebuilder:object:root=true
//+kubebuilder:subresource:status

// NodeCaCerts is the Schema for the nodecacerts API
type NodeCaCerts struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   NodeCaCertsSpec   `json:"spec,omitempty"`
	Status NodeCaCertsStatus `json:"status,omitempty"`
}

//+kubebuilder:object:root=true

// NodeCaCertsList contains a list of NodeCaCerts
type NodeCaCertsList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []NodeCaCerts `json:"items"`
}

func init() {
	SchemeBuilder.Register(&NodeCaCerts{}, &NodeCaCertsList{})
}
