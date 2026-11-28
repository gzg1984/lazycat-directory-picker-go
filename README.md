# lazycat-directory-picker-go

懒猫微服通用目录/文件枚举 Go 模块。

该模块提供安全的内部存储目录浏览、外部存储设备浏览，以及可按扩展名过滤的普通文件枚举。配套 npm 模块负责界面。

该模块不包含：

- 仓库数据库或仓库模型
- ISO 索引
- ISO 元数据计算
- 文件复制、移动或上传
- 应用业务接口

## 安装

```bash
go get github.com/gzg1984/lazycat-directory-picker-go
```

配套 npm 包：

```bash
npm install lazycat-directory-picker
```

## 配置

```go
import directorypicker "github.com/gzg1984/lazycat-directory-picker-go"

picker := directorypicker.New(directorypicker.Config{
	InternalRoot:         "/lzcapp/run/mnt/home",
	ExternalRoot:         "/lzcapp/media",
	ExcludedExternalDirs: []string{"RemoteFS"},
	RoutePrefix:          "/api/directory-picker",
})
picker.Register(router)
```

`Config` 字段：

- `InternalRoot`：内部存储根目录，必填。
- `ExternalRoot`：外部存储根目录，必填。
- `ExcludedExternalDirs`：不允许选择的外部设备名，例如 `RemoteFS`。
- `RoutePrefix`：HTTP 路由前缀，默认 `/api/directory-picker`。

## 接口

列出外部存储设备：

```text
GET /api/directory-picker/devices
```

浏览目录：

```text
GET /api/directory-picker/options?internal=true&dir=ISO
GET /api/directory-picker/options?internal=false&external_device_name=USB1&dir=ISO
```

浏览目录和筛选文件：

```text
GET /api/directory-picker/options?internal=true&dir=ISO&include_files=true&extensions=iso
```

参数：

- `internal=true|false`：是否使用内部存储。
- `external_device_name`：外部存储设备名，外部模式必填。
- `dir`：相对目录，可省略表示根目录。
- `include_files=true|1`：是否包含普通文件。
- `extensions=iso,img,txt`：逗号分隔扩展名；前导点可选，不区分大小写。

目录响应：

```json
{
  "dir": "ISO",
  "internal": true,
  "external_device_name": "",
  "entries": [
    { "name": "Ubuntu", "isDir": true, "size": 0 },
    { "name": "ubuntu.iso", "isDir": false, "size": 6482409472 }
  ]
}
```

## 安全约束

- 禁止 `..` 路径穿越
- 禁止外部设备名包含 `/`
- 禁止访问配置根目录之外的路径
- 外部设备名不能匹配 `ExcludedExternalDirs`
- 返回的普通文件只来自用户请求的目录
- Go 模块不会暴露绝对目标路径给调用方

## 应用集成模式

Go 模块负责枚举。应用后端负责选择后的业务逻辑，例如：

```go
// 浏览：由 directorypicker 模块提供
picker.Register(router)

// 选择后的应用逻辑：由应用自行实现
router.POST("/api/import-file", func(c *gin.Context) {
	// 读取应用自己的请求结构并验证路径
	// 执行复制、索引、入库或上传等业务操作
})
```

这样共享模块不会依赖应用的仓库、ISO 或数据库模型。
