package tests_utils

import (
	"context"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/watch"
	"k8s.io/client-go/tools/cache"
	"kubevirt.io/application-aware-quota/pkg/generated/aaq/clientset/versioned"
	"kubevirt.io/application-aware-quota/staging/src/kubevirt.io/application-aware-quota-api/pkg/apis/core/v1alpha1"
)

// NewARQInformer returns an ApplicationAwareResourceQuota informer backed by the given clientset.
func NewARQInformer(cs versioned.Interface) cache.SharedIndexInformer {
	return newInformer(&cache.ListWatch{
		ListFunc: func(options metav1.ListOptions) (runtime.Object, error) {
			return cs.AaqV1alpha1().ApplicationAwareResourceQuotas(metav1.NamespaceAll).List(context.TODO(), options)
		},
		WatchFunc: func(options metav1.ListOptions) (watch.Interface, error) {
			return cs.AaqV1alpha1().ApplicationAwareResourceQuotas(metav1.NamespaceAll).Watch(context.TODO(), options)
		},
	}, &v1alpha1.ApplicationAwareResourceQuota{})
}

// NewAAQJobQueueConfigInformer returns an AAQJobQueueConfig informer backed by the given clientset.
func NewAAQJobQueueConfigInformer(cs versioned.Interface) cache.SharedIndexInformer {
	return newInformer(&cache.ListWatch{
		ListFunc: func(options metav1.ListOptions) (runtime.Object, error) {
			return cs.AaqV1alpha1().AAQJobQueueConfigs(metav1.NamespaceAll).List(context.TODO(), options)
		},
		WatchFunc: func(options metav1.ListOptions) (watch.Interface, error) {
			return cs.AaqV1alpha1().AAQJobQueueConfigs(metav1.NamespaceAll).Watch(context.TODO(), options)
		},
	}, &v1alpha1.AAQJobQueueConfig{})
}

func newInformer(lw *cache.ListWatch, obj runtime.Object) cache.SharedIndexInformer {
	return cache.NewSharedIndexInformer(lw, obj, 0, cache.Indexers{cache.NamespaceIndex: cache.MetaNamespaceIndexFunc})
}
