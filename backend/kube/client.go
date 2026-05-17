package kube

import (
	"context"
	"path/filepath"

	appsv1 "k8s.io/api/apps/v1"
	v1 "k8s.io/api/core/v1"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"os"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)

type KubeClient struct {
	Clientset *kubernetes.Clientset
}

func NewKubeClient() (*KubeClient, error) {

	home, _ := os.UserHomeDir()

	kubeconfig := filepath.Join(home, ".config/k3d/kubeconfig-localdev.yaml")

	config, err := clientcmd.BuildConfigFromFlags("", kubeconfig)
	if err != nil {
		return nil, err
	}

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, err
	}

	return &KubeClient{
		Clientset: clientset,
	}, nil
}

func (k *KubeClient) GetNamespaces() ([]string, error) {

	nsList, err := k.Clientset.CoreV1().
		Namespaces().
		List(context.Background(), metav1.ListOptions{})

	if err != nil {
		return nil, err
	}

	var namespaces []string

	for _, ns := range nsList.Items {
		namespaces = append(namespaces, ns.Name)
	}

	return namespaces, nil
}

func (k *KubeClient) GetPods(namespace string) ([]v1.Pod, error) {

	pods, err := k.Clientset.CoreV1().
		Pods(namespace).
		List(context.Background(), metav1.ListOptions{})

	if err != nil {
		return nil, err
	}

	return pods.Items, nil
}

func (k *KubeClient) GetDeployments(namespace string) ([]appsv1.Deployment, error) {

	deployments, err := k.Clientset.AppsV1().
		Deployments(namespace).
		List(context.Background(), metav1.ListOptions{})

	if err != nil {
		return nil, err
	}

	return deployments.Items, nil
}
