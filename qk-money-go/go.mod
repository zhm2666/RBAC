module qk-money-go

// Go语言版本声明，使用Go 1.21+特性
go 1.21

// 项目依赖包
require (
	github.com/gin-gonic/gin v1.9.1           // Gin Web框架，轻量级高性能HTTP框架
	github.com/golang-jwt/jwt/v5 v5.2.0      // JWT认证库，用于生成和验证JSON Web Token
	github.com/google/uuid v1.5.0             // UUID生成库，用于生成唯一标识符
	github.com/spf13/viper v1.18.2            // 配置管理库，支持多格式配置文件
	golang.org/x/crypto v0.18.0               // Go加密库，提供密码加密功能(bcrypt)
	gorm.io/driver/mysql v1.5.2               // MySQL数据库驱动，用于GORM框架
	gorm.io/gorm v1.25.5                      // ORM框架，简化数据库操作
)

// 开发依赖
require (
	github.com/bytedance/sonic v1.10.2         // JSON序列化库，高性能JSON编解码
	github.com/fsnotify/fsnotify v1.7.0        // 文件系统事件监控库
	github.com/gabriel-vasile/mimetype v1.4.3  // MIME类型检测库
	github.com/gin-contrib/sse v0.1.0          // Gin框架扩展，提供更好的数据绑定
	github.com/go-playground/locales v0.14.1   // 国际化本地化支持
	github.com/go-playground/universal-translator v0.18.1 // 通用翻译器
	github.com/go-playground/validator/v10 v10.16.0 // 数据验证库
	github.com/go-sql-driver/mysql v1.7.1      // MySQL驱动
	github.com/hashicorp/hcl v1.0.0           // HCL配置文件解析库
	github.com/jinzhu/inflection v1.0.0        // 复数形式转换库
	github.com/jinzhu/now v1.1.5              // 时间处理库
	github.com/json-iterator/go v1.1.12        // JSON处理库
	github.com/klauspost/cpuid/v2 v2.2.6       // CORS支持库
	github.com/leodido/go-urn v1.2.4          // URL标准化库
	github.com/magiconair/properties v1.8.7    // 属性文件解析库
	github.com/mattn/go-isatty v0.0.20        // ANSI转义序列检测库
	github.com/mitchellh/mapstructure v1.5.0   // 结构体映射库
	github.com/modern-go/concurrent v0.0.0-20180306012644-bacd9c7ef1dd // 并发处理库
	github.com/modern-go/reflect2 v1.0.2      // 反射操作库
	github.com/pelletier/go-toml/v2 v2.1.1    // TOML配置文件解析库
	github.com/twitchyliquid64/golang-asm v0.15.1 // 汇编优化库
	github.com/ugorji/go/codec v1.2.12        // 编解码支持库
	golang.org/x/arch v0.6.0                  // 架构支持库
	golang.org/x/net v0.20.0                  // 网络编程库
	golang.org/x/sys v0.16.0                  // 系统调用库
	golang.org/x/text v0.14.0                 // 文本处理库
	google.golang.org/protobuf v1.32.0        // Protocol Buffers库
	gopkg.in/yaml.v3 v3.0.1                  // YAML配置文件解析库
)
