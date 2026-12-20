package chartRef

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"strings"
	"testing"

	"github.com/devtron-labs/devtron/internal/i18n"
	"github.com/devtron-labs/devtron/internal/util"
	"go.uber.org/zap"
)

type uploadTemplateService struct{ util.ChartTemplateService }

func (uploadTemplateService) GetDir() string { return "upload" }

func TestChartUploadValidationMessages(t *testing.T) {
	var archive bytes.Buffer
	gz := gzip.NewWriter(&archive)
	tw := tar.NewWriter(gz)
	if err := tw.WriteHeader(&tar.Header{Name: "example/", Typeflag: tar.TypeDir, Mode: 0755}); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	service := ChartRefServiceImpl{chartTemplateService: uploadTemplateService{}, logger: zap.NewNop().Sugar()}
	_, err := service.ExtractChartIfMissing(archive.Bytes(), t.TempDir(), "")
	validation, ok := err.(i18n.ValidationError)
	if !ok {
		t.Fatalf("没有返回可公开的 Chart 校验错误：%v", err)
	}
	data, err := json.Marshal(util.ApiError{UserMessage: validation})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{i18n.Translate("Chart.yaml file not present in the directory"), ".image_descriptor_template.json"} {
		if !strings.Contains(string(data), want) {
			t.Errorf("缺少校验详情 %q：%s", want, data)
		}
	}
}
