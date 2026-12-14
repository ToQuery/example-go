package afero

import (
	"os"
	"testing"

	"github.com/spf13/afero"
)

func Test1(t *testing.T) {
	// 使用普通的OsFs和BasePathFs组合，实现持久化存储
	// 通过使用以点开头的目录名来确保在访达中默认不可见
	basePath := "/Users/toquery/Projects/Example/example-go/data/.temp_hidden"
	
	// 创建基础目录（如果不存在）
	if err := os.MkdirAll(basePath, 0700); err != nil {
		t.Error("创建基础目录失败:", err)
		return
	}
	
	// 使用操作系统文件系统作为底层存储
	osFs := afero.NewOsFs()
	
	// 使用BasePathFs限制文件系统的根路径
	// 使用以点开头的目录确保在访达中不可见
	jailedFs := afero.NewBasePathFs(osFs, basePath)
	
	// 测试创建或读取文件
	data := []byte("这是测试数据，会被持久化存储")
	fileName := ".application_data.dat" // 使用.开头的文件名，增加隐藏性
	
	// 尝试读取已有的文件内容
	existingData, err := afero.ReadFile(jailedFs, fileName)
	if err == nil {
		// 如果文件存在，输出之前的内容
		t.Log("读取到上次的数据:", string(existingData))
	} else if os.IsNotExist(err) {
		// 如果文件不存在，这是第一次运行
		t.Log("文件不存在，这是第一次运行")
	} else {
		t.Error("读取文件失败:", err)
		return
	}
	
	// 写入新数据
	if err := afero.WriteFile(jailedFs, fileName, data, 0600); err != nil {
		t.Error("写入文件失败:", err)
		return
	}
	
	// 验证写入成功
	writtenData, err := afero.ReadFile(jailedFs, fileName)
	if err != nil {
		t.Error("验证读取失败:", err)
		return
	}
	
	if string(writtenData) != string(data) {
		t.Error("数据不匹配")
		return
	}
	
	// 测试通过，说明文件已成功持久化存储，并且在访达中不可见
	t.Log("测试通过: 文件已持久化存储在", basePath, "目录下的", fileName, "文件中，且在访达中默认不可见")
	
	// 注意：以点开头的目录和文件在macOS访达中默认是隐藏的
	// 但用户可以通过命令行或设置显示隐藏文件来查看
	// 这是macOS系统级别的隐藏机制，不需要额外的加密
}
