package main

import (
	"context"
	"kube-ui/backend/kube"
)

type App struct {
	ctx        context.Context
	kubeClient *kube.KubeClient
}

func NewApp() *App {

	client, err := kube.NewKubeClient()
	if err != nil {
		panic(err)
	}

	return &App{
		kubeClient: client,
	}
}

func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) GetNamespaces() ([]string, error) {
	return a.kubeClient.GetNamespaces()
}

func (a *App) GetPods(namespace string) (interface{}, error) {
	return a.kubeClient.GetPods(namespace)
}

func (a *App) GetDeployments(namespace string) (interface{}, error) {
	return a.kubeClient.GetDeployments(namespace)
}
