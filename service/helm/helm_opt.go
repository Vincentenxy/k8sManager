package helm

import (
	"k8sManger/internal/config"
	"k8sManger/response"
	"log"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"gopkg.in/yaml.v3"
	"helm.sh/helm/v3/pkg/action"
	"helm.sh/helm/v3/pkg/chart/loader"
	"helm.sh/helm/v3/pkg/downloader"
	"helm.sh/helm/v3/pkg/getter"
	"helm.sh/helm/v3/pkg/registry"
)

type HelmOptRequest struct {
	ClusterId string `json:"clusterId"`
	Namespace string `json:"namespace"`
}

// 前端传入结构体
type HelmInstallRequest struct {
	HelmOptRequest
	RepoName    string `json:"repoName" binding:"required"`
	ChartName   string `json:"chartName" binding:"required"`
	ReleaseName string `json:"releaseName" binding:"required"`
	ValuesYaml  string `json:"valuesYaml"`
}

func HelmInstall(c *gin.Context) {
	var req HelmInstallRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ParamError(c, "参数错误："+err.Error())
		return
	}

	// ==========================
	// 1. 获取 RESTClientGetter（给Helm用，关键！）
	// ==========================
	restConfig, err := config.GetRestConfigByClusterId(req.ClusterId)
	if err != nil {
		response.FailMsg(c, "could not get config："+err.Error())
		return
	}

	chartRepo, err := config.GetChartRepoByName(req.RepoName)
	if err != nil {
		response.FailMsg(c, "helm chart repo error："+err.Error())
		return
	}

	chartPath, err := downloadChartFromRepo(chartRepo.URL, req.ChartName)
	if err != nil {
		response.FailMsg(c, "download chart error："+err.Error())
		return
	}

	chartObj, err := loader.Load(chartPath)
	if err != nil {
		response.FailMsg(c, "load chart error："+err.Error())
		return
	}

	// ==========================
	// 5. 解析前端传的 values.yaml
	// ==========================
	var values map[string]interface{}
	if req.ValuesYaml != "" {
		if err := yaml.Unmarshal([]byte(req.ValuesYaml), &values); err != nil {
			response.ParamError(c, "values yaml 解析失败")
			return
		}
	}

	// ==========================
	// 6. Helm 安装执行
	// ==========================

	restGetter := NewSimpleRESTClientGetter(restConfig)
	actionConfig := new(action.Configuration)
	if err := actionConfig.Init(
		restGetter,
		req.Namespace,
		"secret", // Helm 存储驱动
		log.Printf,
	); err != nil {
		response.FailMsg(c, "helm init error："+err.Error())
		return
	}

	uninstallClient := action.NewUninstall(actionConfig)
	_, err = uninstallClient.Run(req.ReleaseName)

	installClient := action.NewInstall(actionConfig)
	installClient.Namespace = req.Namespace
	installClient.ReleaseName = req.ReleaseName
	installClient.Wait = true
	installClient.Timeout = 5 * time.Minute

	release, err := installClient.Run(chartObj, values)
	if err != nil {
		response.FailMsg(c, "安装失败："+err.Error())
		return
	}

	response.Success(c, "安装成功："+release.Name)
}

func downloadChartFromRepo(repoUrl, chartName string) (string, error) {
	// 1. 定义仓库
	//repoEntry := &repo.Entry{
	//	Name: "temp-repo",
	//	URL:  repoUrl,
	//}

	// 2. 创建缓存目录
	cacheDir := "./charts_cache"
	_ = os.MkdirAll(cacheDir, 0755)

	// 3. 必须的 HTTP 下载器
	providers := getter.Providers{
		getter.Provider{
			Schemes: []string{"http", "https"},
			New:     getter.NewHTTPGetter,
		},
		// 👇 必须加这个 OCI 支持
		getter.Provider{
			Schemes: []string{"oci"},
			New:     getter.NewOCIGetter, // 专门处理 oci://
		},
	}

	// 4. 创建 Helm 官方标准下载器
	downloader := &downloader.ChartDownloader{
		Out:             os.Stdout,
		RepositoryCache: cacheDir,
		Getters:         providers,
	}
	downloader.RegistryClient, _ = registry.NewClient()

	// 5. 拼接 Chart 完整路径（必须是  repo/chart-name 格式）
	chartRef := repoUrl + "/" + chartName

	// 6. ✅ 完全匹配官方方法签名！3 个参数！
	// 方法签名：func (c *ChartDownloader) DownloadTo(ref, version, dest string)
	chartPath, _, err := downloader.DownloadTo(
		chartRef, // chart 引用: repo/chart-name
		"",       // 版本，空为最新
		cacheDir, // 下载到哪里
	)

	return chartPath, err
}
