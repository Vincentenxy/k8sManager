package k8s

import (
	"context"
	"fmt"
	"k8sManger/helm"
	"k8sManger/response"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"helm.sh/helm/v3/pkg/action"
	"helm.sh/helm/v3/pkg/chart/loader"
	"helm.sh/helm/v3/pkg/cli"
	"helm.sh/helm/v3/pkg/downloader"
	"helm.sh/helm/v3/pkg/getter"
)

type DeploymentOpt struct {
	App
	AppManager
}

func InstallDeployment(c *gin.Context) {
	var req App
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		response.ParamError(c, "parameter error "+err.Error())
		return
	}

	err := Install(c, &req)
	if err != nil {
		response.FailMsg(c, err.Error())
	} else {
		response.Ok(c)
	}
}

func Install(ctx context.Context, req *App) error {
	// 1. 获取 K8s 配置
	restConfig, err := GetRestConfigByClusterId(req.ClusterId)
	if err != nil {
		return fmt.Errorf("获取集群配置失败: %v", err)
	}

	// 2. 获取仓库 URL
	config := helm.GetRepoConfig(req.RepoName)
	if config == nil {
		return fmt.Errorf("仓库 %s 未配置", req.RepoName)
	}

	// 3. Helm 基础环境
	settings := cli.New()
	clientGetter := helm.NewSimpleRESTClientGetter(restConfig) // 你已有的完整实现

	// 4. 初始化 Helm Action Config
	cfg := new(action.Configuration)
	if err := cfg.Init(
		clientGetter,
		req.Namespace,
		"secret",
		nil,
	); err != nil {
		return fmt.Errorf("helm config 初始化失败: %v", err)
	}

	// 5. 准备 Chart 下载
	chartPath := fmt.Sprintf("%s/%s", repoURL, req.Chart)

	tmpDir, err := os.MkdirTemp("", "helm-chart-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmpDir)

	// 6. 下载 Chart（支持 OCI + HTTPS）
	client := downloader.ChartDownloader{
		Out:     os.Stdout,
		Getters: getter.All(settings),
		Options: []getter.Option{},
	}

	_, _, err = client.DownloadTo(chartPath, req.Version, tmpDir)
	if err != nil {
		return fmt.Errorf("下载 Chart 失败: %v", err)
	}

	// 7. 加载 Chart
	chartFile := filepath.Join(tmpDir, req.Chart+"-"+req.Version+".tgz")
	chrt, err := loader.Load(chartFile)
	if err != nil {
		return fmt.Errorf("加载 Chart 失败: %v", err)
	}

	// 8. 安装配置
	install := action.NewInstall(cfg)
	install.ReleaseName = req.ReleaseName
	install.Namespace = req.Namespace
	install.Version = req.Version
	install.CreateNamespace = req.CreateNamespace
	install.Wait = req.Wait

	// 9. 使用你的 Values 安装
	_, err = install.Run(chrt, req.Values)
	if err != nil {
		return fmt.Errorf("安装失败: %v", err)
	}

	return nil
}
