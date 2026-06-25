# QuantCone Console — 定制开发说明（CUSTOMIZE.md）

本仓库基于 [QuantumNous/new-api](https://github.com/QuantumNous/new-api)（AGPLv3）二次开发。
为了让我们能够长期跟随上游迭代，请所有 QuantCone 定制改动遵循 **改动隔离原则**。

## 改动隔离原则

1. **优先新增文件**，不要改动 new-api 既有文件。
2. 必须改动既有文件时，**最小化改动面积**，并在本文件 `## Modified upstream files` 节登记。
3. 所有 QuantCone 自有逻辑放到以下位置：

   - 后端：
     - `constant/quantcone/`（品牌常量、邮件模板）
     - `controller/quantcone/`（QuantCone 私有 HTTP 处理器）
     - `service/quantcone/`（QuantCone 私有业务逻辑）
     - `model/quantcone/`（额外数据表与查询）
   - 前端：
     - `web/default/src/quantcone/`（QuantCone 私有页面、组件、主题）
     - `web/default/src/quantcone/theme.css`（覆盖变量入口）

4. **禁止** 把任何敏感配置（API Key、客户名单、生产 Stripe key、企业邮件模板）提交到 git。
   仅放在 `.env`、`config/local.yaml` 等被 `.gitignore` 排除的位置。

## 分支策略

```
upstream/main
   │
   ▼
origin/main  ← 跟随 upstream，靠 .github/workflows/sync-upstream.yml 自动同步
   │
   ▼
origin/customize ← QuantCone 定制开发分支（默认分支）
   │
   ▼
origin/release/* ← 部署用 tag/分支
```

- 上游更新先合并到 `main`，再由 `customize` 通过 `git merge main` 拉取。
- 任何冲突在 `customize` 分支解决，不要改 `main`。

## Modified upstream files

> 一旦你改了 new-api 既有文件，请在下方追加一条记录（最近的写在最上）。
> 字段：`<文件路径>` / 改动目的 / 关联 PR 或 commit。

（暂无）

## License 合规

- 本仓库整体采用 AGPLv3，所有 QuantCone 定制源码必须开源。
- README、控制台 footer、产品对外 about 页保留 new-api 出处声明：
  `Frontend design and development by New API contributors.`
- 商业授权咨询：support@quantumnous.com（new-api 官方）。
