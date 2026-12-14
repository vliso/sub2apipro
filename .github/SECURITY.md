# Security Policy

[English](#english) | [中文](#中文)

## English

### Reporting a Vulnerability

**Please do not report security vulnerabilities through public issues, pull requests, or discussions.**

Report them privately through GitHub's private vulnerability reporting in this repository:

(Repository → **Security** tab → **Report a vulnerability**.) Only the repository maintainers can see the report, and the advisory becomes the place to discuss, fix, and publish the resolution.

A useful report includes:

- The affected component and version (release tag or commit)
- Impact: what an attacker can do and which privileges they need
- Minimal reproduction steps or a proof of concept
- Any non-default configuration required to trigger the issue
- A suggested fix, if you have one

### Supported Versions

VSVE (`sub2apipro`) ships security fixes in new releases rather than backporting to older versions.

| Version | Supported |
| ------- | --------- |
| Latest release (`2.1.x`) | ✅ |
| Older releases | ❌ |

Please confirm that the issue reproduces on the latest release or on `main` before reporting.

### Scope

In scope: the VSVE (`sub2apipro`) backend, frontend, Docker images, and deployment templates in this repository.

Usually out of scope:

- Issues that require already-compromised admin credentials or server access
- Risks arising from explicitly weakening documented security settings (for example, disabling `security.url_allowlist`)
- Vulnerabilities in upstream AI providers or third-party dependencies with no VSVE-specific impact (please report those upstream)
- Missing best-practice headers or scanner output without a demonstrated impact

### Disclosure Process

1. We acknowledge the report and assess its validity and severity.
2. We develop a fix privately and verify it against the affected deployment paths.
3. We publish a new release tag and container image containing the fix.

## 中文

### 报告漏洞

**请不要通过公开的 Issue、Pull Request 或 Discussion 报告安全漏洞。**

请直接在本仓库的 GitHub 私密漏洞报告功能中提交：

（仓库 → **Security** 标签页 → **Report a vulnerability**。）报告仅仓库维护者可见，后续的讨论与修复均在该私密安全公告中进行。

报告中建议包含：

- 受影响的组件与版本（Release tag 或 commit）
- 影响：攻击者能做什么、需要什么权限
- 最小复现步骤或 PoC
- 触发问题所需的非默认配置
- 修复建议（如有）

### 支持的版本

VSVE（`sub2apipro`）的安全修复随最新版本发布，不向更早的版本回移。

| 版本 | 是否支持 |
| ---- | -------- |
| 最新 Release（`2.1.x`） | ✅ |
| 更早的版本 | ❌ |

报告前请先确认问题在最新 Release 或 `main` 上仍可复现。

### 范围

范围内：本仓库中的 VSVE（`sub2apipro`）后端、前端、Docker 镜像与部署模板文件。

通常不在范围内：

- 需要事先已掌握管理员凭据或服务器权限才能利用的问题
- 因主动关闭文档中的安全配置（如关闭 `security.url_allowlist`）而产生的风险
- 上游 AI 服务商或第三方依赖自身的漏洞，且对本项目无特定影响（请向上游报告）
- 仅缺少最佳实践响应头或扫描器输出，但未证明实际影响

### 披露流程

1. 我们确认收到报告，并评估其有效性与严重程度。
2. 我们在私密通道中开发修复并进行回归验证。
3. 我们发布包含修复的新版本标签与容器镜像。
