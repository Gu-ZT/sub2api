# AGENTS.md

本仓库在保留上游 `frontend/` 目录原样不变的前提下，使用 `@dsh-plugin/dsh-ui-components-vue@next`（基于 Arco Design Vue、HeroUI 风格）在独立的 `neo-frontend/` 目录中重写并维护前端，以防止 rebase 上游时产生大规模冲突。

## 目录分工

- `frontend/`：**上游原始前端镜像目录**。禁止在其中进行本分支的 UI 改写或样式重构，确保 rebase 上游时零冲突。
- `neo-frontend/`：**当前生效的前端工程**（`Makefile` 与 `Dockerfile` 默认构建目标均为 `neo-frontend/`，构建产物输出到 `backend/internal/web/dist`）。

## 上游 Rebase 同步规范（必读）

每当从上游（如 `upstream/main` 或其他上游分支）执行 `git rebase` / `git merge` 时，**必须**检查上游是否包含 `frontend/` 目录的更新；如果有任何前端更新，**必须在 `neo-frontend/` 中同步完成对应更新**：

1. **检查上游前端变更范围**
   ```bash
   git diff --stat <rebase-before-sha>..<rebase-after-sha> -- frontend/
   ```
   或查看 rebase 期间涉及 `frontend/` 的提交列表：
   ```bash
   git log --oneline <old-upstream>..<new-upstream> -- frontend/
   ```

2. **分类同步到 `neo-frontend/`**
   - **非 UI 逻辑层**（`src/api/`、`src/stores/`、`src/types/`、`src/i18n/`、`src/utils/`、`src/composables/`、`src/constants/`、`src/router/`、`package.json` 业务依赖）：将上游新增/修复完整同步到 `neo-frontend/` 对应路径。
   - **公共 UI 组件与布局层**（`src/components/common/`、`src/components/layout/`、`src/App.vue`、`src/main.ts`、`src/styles/dsh-theme.css`）：只同步新增的 props / emits / slots / 行为逻辑，**保持基于 `@dsh-plugin/dsh-ui-components-vue` 和 `DshProvider` 的实现**，不要回退为原始未封装组件。
   - **业务视图与功能组件**（`src/views/`、`src/components/`、`src/features/`）：同步上游业务逻辑、接口字段与交互修复；新增 UI 元素优先复用 `@dsh-plugin/dsh-ui-components-vue` 组件（如 `Button`、`Input`、`TextArea`、`Select`、`Switch`、`Modal`、`Drawer`、`Dropdown`、`Tag`、`Card`、`Alert`、`Spin`、`Pagination`、`EmptyState`、`Popover` 等）及 `src/components/common/` 封装组件。
   - **浮层组件约束**：`@dsh-plugin/dsh-ui-components-vue` 的浮层组件（`Modal`、`Drawer`、`Dropdown`、`Popover`、`Tooltip`、`Select` 等）依赖 `DshProvider` 上下文；在可能被单元测试独立挂载的通用组件中，使用 `DshOverlaySafe` 包装以避免脱离 `App.vue` 报错。

3. **保持构建入口一致**
   - `Makefile`（`FRONTEND_DIR ?= neo-frontend`）与 `Dockerfile`（`WORKDIR /app/neo-frontend`）默认指向 `neo-frontend/`。如果上游修改了这两个文件，rebase 解决冲突后需确认默认前端构建入口仍为 `neo-frontend/`。

4. **同步后必做验收**
   ```bash
   pnpm --dir neo-frontend run typecheck
   pnpm --dir neo-frontend run check:i18n
   pnpm --dir neo-frontend run build
   make test-frontend-critical
   ```
   确认类型检查、i18n 完整性、生产构建及关键单元测试全部通过后再提交。
