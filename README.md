# lazycat-directory-picker-go

懒猫微服目录选择器配套的 Go 模块。它提供安全的内部存储目录浏览和外部存储设备浏览接口，供前端 npm 组件直接调用。

该模块和 `lazycat-directory-picker` npm 模块成套使用：Go 模块负责目录枚举与路径校验，npm 模块负责目录选择界面。

## 安装

在最终的独立仓库中，模块路径与当前仓库地址保持一致：

```bash
go get github.com/gzg1984/lazycat-directory-picker-go
```

## 使用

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

接口：

- `GET /api/directory-picker/devices`：列出外部存储设备
- `GET /api/directory-picker/options?internal=true&dir=foo`：列出内部存储目录
- `GET /api/directory-picker/options?internal=false&external_device_name=USB1&dir=foo`：列出外部存储目录

响应中的 `dir` 是相对目录，成功后的目录值可以直接作为仓库根目录保存。

安全约束：

- 禁止 `..` 路径穿越
- 禁止外部设备名包含 `/`
- 只能访问配置的根目录
- 返回值只包含目录，不包含普通文件
