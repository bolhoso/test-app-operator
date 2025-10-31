package v1

import "k8s.io/apimachinery/pkg/runtime"

func (in *LucasApp) DeepCopyInto(out *LucasApp) {
	out.TypeMeta = in.TypeMeta
	out.ObjectMeta = in.ObjectMeta
	out.Spec = LucasAppSpec{
		Volumes: in.Spec.Volumes,
		Ports:   in.Spec.Ports,
		Image:   in.Spec.Image,
		EnvFrom: in.Spec.EnvFrom,
	}
}

func (in *LucasApp) DeepCopyObject() runtime.Object {
	out := LucasApp{}
	in.DeepCopyInto(&out)

	return &out
}

func (in *LucasAppList) DeepCopyObject() runtime.Object {
	out := LucasAppList{}
	out.TypeMeta = in.TypeMeta
	out.ListMeta = in.ListMeta

	if in.Items != nil {
		out.Items = make([]LucasApp, len(in.Items))
		for i := range in.Items {
			in.Items[i].DeepCopyInto(&out.Items[i])
		}
	}
	return &out
}
