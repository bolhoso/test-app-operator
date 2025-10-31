package v1

import metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

type LucasAppList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`

	Items []LucasApp `json:"items"`
}

type LucasApp struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec LucasAppSpec `json:"spec"`
}

type LucasAppSpec struct {
	Image   string            `json:"image"`
	Volumes []LucasAppVolume  `json:"volumes"`
	Ports   []LucasAppPortMap `json:"ports"`
	EnvFrom string            `json:"envFrom"`
}

type LucasAppVolume struct {
	VolumeName string `json:"volume-name"`
	Path       string `json:"path"`
}

type LucasAppPortMap struct {
	Name     string `json:"name"`
	Internal int    `json:"internal"`
	External int    `json:"external"`
}
