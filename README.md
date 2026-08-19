## FCMBox Job

自动化脚本模板，可以参考部署到类似 `Azure Container App Job` 上

### 环境变量

- `FCM_AUTH` FCM 后端的验证信息
- `FCM_URL` FCM 后端的地址

模板中的默认 Job 是查询 IP 信息并返回结果，可以配置 `IP_URL` 来修改 `IP` 信息提供商
