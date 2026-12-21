#!/usr/bin/env bash
set -euo pipefail

# 将 GitHub 上的代码、分支、标签和 Release 资产同步到 CNB 镜像仓库。
# 依赖环境变量：CNB_TOKEN、TAG、GITHUB_REPOSITORY、GH_TOKEN（以及 GITHUB_SHA）。

: "${CNB_TOKEN:?缺少 CNB_TOKEN secret，请在 GitHub 仓库 Settings -> Secrets and variables -> Actions 中配置}"
CNB_REPO="${CNB_REPO:-yisier1/nps}"
TAG="${TAG:-${GITHUB_REF_NAME:?缺少 TAG}}"
GITHUB_REPOSITORY="${GITHUB_REPOSITORY:?缺少 GITHUB_REPOSITORY}"
API="${CNB_API_ENDPOINT:-https://api.cnb.cool}"
API="${API%/}"
WEB="${CNB_WEB_ENDPOINT:-https://cnb.cool}"
WEB="${WEB%/}"
TARGET_COMMITISH="${GITHUB_SHA:-$TAG}"

WORKDIR="$(mktemp -d)"
trap 'rm -rf "$WORKDIR"' EXIT

# ==================== 1. 同步代码（分支 + 标签） ====================
echo "==> 同步代码到 CNB: ${CNB_REPO}"
git fetch --no-tags origin '+refs/heads/*:refs/remotes/origin/*'
git fetch --tags --force origin

AUTH_HEADER="$(printf 'cnb:%s' "$CNB_TOKEN" | base64 -w0)"
push_git() {
	git -c "http.https://cnb.cool/.extraheader=Authorization: Basic ${AUTH_HEADER}" \
		push --force "https://cnb.cool/${CNB_REPO}.git" "$@"
}

DEFAULT_BRANCH="$(git symbolic-ref --short refs/remotes/origin/HEAD 2>/dev/null | sed 's#^origin/##' || true)"
if [ -z "$DEFAULT_BRANCH" ]; then
	DEFAULT_BRANCH="master"
fi

# 镜像 GitHub 全部分支；同时把默认分支映射到 main，兼容 CNB 新建仓库默认分支为 main 的情况。
if [ "$DEFAULT_BRANCH" != "main" ]; then
	push_git '+refs/remotes/origin/*:refs/heads/*' "+refs/remotes/origin/${DEFAULT_BRANCH}:refs/heads/main"
else
	push_git '+refs/remotes/origin/*:refs/heads/*'
fi
push_git 'refs/tags/*:refs/tags/*'

# ==================== 2. 下载 GitHub Release 资产 ====================
echo "==> 下载 GitHub Release 资产: ${TAG}"
ASSET_DIR="${WORKDIR}/assets"
mkdir -p "${ASSET_DIR}"
gh release download "$TAG" --repo "$GITHUB_REPOSITORY" --dir "$ASSET_DIR" --pattern '*'
rm -f "${ASSET_DIR}/latest.json"

ASSET_COUNT="$(find "$ASSET_DIR" -maxdepth 1 -type f | wc -l | tr -d ' ')"
if [ "$ASSET_COUNT" -eq 0 ]; then
	echo "::error::GitHub Release ${TAG} 没有可同步的资产"
	exit 1
fi

gh release view "$TAG" --repo "$GITHUB_REPOSITORY" \
	--json tagName,name,body,isPrerelease,publishedAt > "${WORKDIR}/gh-release.json"

RELEASE_NAME="$(jq -r 'if .name != null and .name != "" then .name else .tagName end' "${WORKDIR}/gh-release.json")"
PUBLISHED_AT="$(jq -r '.publishedAt // ""' "${WORKDIR}/gh-release.json")"
PRERELEASE="$(jq -r '.isPrerelease // false' "${WORKDIR}/gh-release.json")"
if [ "$PRERELEASE" = "true" ]; then
	MAKE_LATEST="false"
else
	MAKE_LATEST="true"
fi

# Release 说明与 GitHub workflow 的 release_notes 任务保持一致：优先从 changelog 提取。
NOTES_FILE="${WORKDIR}/release-notes.md"
: > "$NOTES_FILE"
if [ -f docs/changelog/index.md ]; then
	awk -v v="$TAG" '
		$0 ~ "^- .* " v "$" { f=1; next }
		f && /^- / { exit }
		f { print }
	' docs/changelog/index.md | sed 's/^  //' > "$NOTES_FILE" || true
fi
if ! grep -q '[^[:space:]]' "$NOTES_FILE"; then
	jq -r '.body // ""' "${WORKDIR}/gh-release.json" > "$NOTES_FILE"
fi

# ==================== 3. 生成 latest.json 元数据 ====================
ASSETS_JSON="${WORKDIR}/assets.json"
echo '[]' > "$ASSETS_JSON"
while IFS= read -r -d '' file; do
	name="$(basename "$file")"
	size="$(stat -c%s "$file")"
	url="${WEB}/${CNB_REPO}/-/releases/download/${TAG}/${name}"
	jq --arg name "$name" --argjson size "$size" --arg url "$url" \
		'. + [{"name": $name, "size": $size, "browser_download_url": $url}]' \
		"$ASSETS_JSON" > "${ASSETS_JSON}.tmp"
	mv "${ASSETS_JSON}.tmp" "$ASSETS_JSON"
done < <(find "$ASSET_DIR" -maxdepth 1 -type f -print0 | sort -z)

jq -n \
	--arg tag "$TAG" \
	--arg name "$RELEASE_NAME" \
	--rawfile body "$NOTES_FILE" \
	--arg published "$PUBLISHED_AT" \
	--argjson prerelease "$PRERELEASE" \
	--arg slug "$CNB_REPO" \
	--slurpfile assets "$ASSETS_JSON" \
	'{
		tag_name: $tag,
		name: $name,
		body: $body,
		published_at: $published,
		prerelease: $prerelease,
		html_url: ("https://cnb.cool/" + $slug + "/-/releases/tag/" + $tag),
		assets: $assets[0]
	}' > "${ASSET_DIR}/latest.json"

# ==================== 4. 创建/更新 CNB Release ====================
cnb_api() {
	local method="$1" url="$2" output="$3"
	shift 3
	curl -sS --connect-timeout 15 --max-time 120 \
		-X "$method" -o "$output" -w '%{http_code}' \
		-H "Accept: application/vnd.cnb.api+json" \
		-H "Authorization: Bearer ${CNB_TOKEN}" \
		"$@" "$url"
}

echo "==> 同步 Release 到 CNB: ${TAG}"
TAG_PATH="$(jq -rn --arg v "$TAG" '$v | @uri')"
LOOKUP_STATUS="$(cnb_api GET "${API}/${CNB_REPO}/-/releases/tags/${TAG_PATH}" "${WORKDIR}/release.json")"

if [ "$LOOKUP_STATUS" = "200" ]; then
	RELEASE_ID="$(jq -r '.id // empty' "${WORKDIR}/release.json")"
	if [ -z "$RELEASE_ID" ]; then
		echo "::error::CNB Release 响应缺少 id"
		exit 1
	fi

	# 先仅更新说明，等所有附件上传完成后再标记为 latest，避免更新检查拿到不完整版本。
	jq -n --arg name "$RELEASE_NAME" --rawfile body "$NOTES_FILE" --argjson prerelease "$PRERELEASE" \
		'{name: $name, body: $body, prerelease: $prerelease, draft: false}' > "${WORKDIR}/patch.json"
	PATCH_STATUS="$(cnb_api PATCH "${API}/${CNB_REPO}/-/releases/${RELEASE_ID}" "${WORKDIR}/patch-resp.json" \
		-H 'Content-Type: application/json' --data-binary @"${WORKDIR}/patch.json")"
	if [ "$PATCH_STATUS" != "200" ]; then
		echo "::error::更新 CNB Release 失败 (HTTP ${PATCH_STATUS}): $(cat "${WORKDIR}/patch-resp.json")"
		exit 1
	fi
	echo "已找到 CNB Release ${TAG} (id=${RELEASE_ID})"
elif [ "$LOOKUP_STATUS" = "404" ]; then
	jq -n \
		--arg tag "$TAG" \
		--arg target "$TARGET_COMMITISH" \
		--arg name "$RELEASE_NAME" \
		--rawfile body "$NOTES_FILE" \
		--argjson prerelease "$PRERELEASE" \
		'{
			tag_name: $tag,
			target_commitish: $target,
			name: $name,
			body: $body,
			draft: false,
			prerelease: $prerelease,
			make_latest: "false"
		}' > "${WORKDIR}/create.json"
	CREATE_STATUS="$(cnb_api POST "${API}/${CNB_REPO}/-/releases" "${WORKDIR}/release.json" \
		-H 'Content-Type: application/json' --data-binary @"${WORKDIR}/create.json")"
	if [ "$CREATE_STATUS" != "201" ] && [ "$CREATE_STATUS" != "200" ]; then
		echo "::error::创建 CNB Release 失败 (HTTP ${CREATE_STATUS}): $(cat "${WORKDIR}/release.json")"
		exit 1
	fi
	RELEASE_ID="$(jq -r '.id // empty' "${WORKDIR}/release.json")"
	if [ -z "$RELEASE_ID" ]; then
		echo "::error::CNB Release 响应缺少 id"
		exit 1
	fi
	echo "已创建 CNB Release ${TAG} (id=${RELEASE_ID})"
else
	echo "::error::查询 CNB Release 失败 (HTTP ${LOOKUP_STATUS}): $(cat "${WORKDIR}/release.json")"
	exit 1
fi

# ==================== 5. 上传附件 ====================
upload_asset_once() {
	local file="$1" name="$2" size="$3"
	local req="${WORKDIR}/upload-req.json"
	local resp="${WORKDIR}/upload-resp.json"
	local status upload_url verify_url put_status

	jq -n --arg name "$name" --argjson size "$size" \
		'{asset_name: $name, size: $size, overwrite: true, ttl: 0}' > "$req"
	status="$(cnb_api POST "${API}/${CNB_REPO}/-/releases/${RELEASE_ID}/asset-upload-url" "$resp" \
		-H 'Content-Type: application/json' --data-binary @"$req" || echo 000)"
	if [ "$status" != "201" ] && [ "$status" != "200" ]; then
		echo "::warning::获取 ${name} 上传地址失败 (HTTP ${status}): $(cat "$resp")" >&2
		return 1
	fi

	upload_url="$(jq -r '.upload_url // empty' "$resp")"
	verify_url="$(jq -r '.verify_url // empty' "$resp")"
	if [ -z "$upload_url" ] || [ -z "$verify_url" ]; then
		echo "::warning::上传地址响应缺少 upload_url/verify_url: $(cat "$resp")" >&2
		return 1
	fi
	case "$verify_url" in
		/*) verify_url="${API}${verify_url}" ;;
		http://*|https://*) ;;
		*) verify_url="" ;;
	esac
	case "$verify_url" in
		"${API}"/*) ;;
		*) verify_url="" ;;
	esac
	if [ -z "$verify_url" ]; then
		echo "::warning::${name} 的 verify_url 异常，拒绝发送令牌" >&2
		return 1
	fi

	put_status="$(curl -sS --connect-timeout 30 --max-time 1200 \
		-o "${WORKDIR}/put-resp.json" -w '%{http_code}' \
		-X PUT -H 'Content-Type: application/octet-stream' \
		--upload-file "$file" "$upload_url" || echo 000)"
	case "$put_status" in
		200|201|204) ;;
		*)
			echo "::warning::上传 ${name} 失败 (HTTP ${put_status})" >&2
			return 1
			;;
	esac

	case "$verify_url" in
		*\?*) verify_url="${verify_url}&ttl=0" ;;
		*) verify_url="${verify_url}?ttl=0" ;;
	esac
	status="$(cnb_api POST "$verify_url" "$resp" || echo 000)"
	case "$status" in
		200|201|204) return 0 ;;
		*)
			echo "::warning::确认 ${name} 上传失败 (HTTP ${status}): $(cat "$resp")" >&2
			return 1
			;;
	esac
}

upload_asset() {
	local file="$1"
	local name size attempt
	name="$(basename "$file")"
	size="$(stat -c%s "$file")"
	for attempt in 1 2 3; do
		if upload_asset_once "$file" "$name" "$size"; then
			echo "已上传 ${name} (${size} bytes)"
			return 0
		fi
		echo "::warning::第 ${attempt} 次上传 ${name} 失败，准备重试" >&2
		sleep "$attempt"
	done
	echo "::error::上传 ${name} 到 CNB 失败"
	return 1
}

# 先上传 latest.json，再上传其余所有 Release 资产。
upload_asset "${ASSET_DIR}/latest.json"
while IFS= read -r -d '' file; do
	if [ "$(basename "$file")" = "latest.json" ]; then
		continue
	fi
	upload_asset "$file"
done < <(find "$ASSET_DIR" -maxdepth 1 -type f -print0 | sort -z)

# ==================== 6. 发布为最新版本 ====================
jq -n \
	--arg name "$RELEASE_NAME" \
	--rawfile body "$NOTES_FILE" \
	--argjson prerelease "$PRERELEASE" \
	--arg make_latest "$MAKE_LATEST" \
	'{
		name: $name,
		body: $body,
		prerelease: $prerelease,
		draft: false,
		make_latest: $make_latest
	}' > "${WORKDIR}/final-patch.json"
FINAL_STATUS="$(cnb_api PATCH "${API}/${CNB_REPO}/-/releases/${RELEASE_ID}" "${WORKDIR}/final-resp.json" \
	-H 'Content-Type: application/json' --data-binary @"${WORKDIR}/final-patch.json")"
if [ "$FINAL_STATUS" != "200" ]; then
	echo "::error::发布 CNB Release 失败 (HTTP ${FINAL_STATUS}): $(cat "${WORKDIR}/final-resp.json")"
	exit 1
fi

# 校验国内公开下载地址可匿名获取最新版本元数据。
if [ "$MAKE_LATEST" = "true" ]; then
	LATEST_TAG="$(curl -sSL --connect-timeout 15 --max-time 60 \
		"${WEB}/${CNB_REPO}/-/releases/latest/download/latest.json" | jq -r '.tag_name // empty' 2>/dev/null || true)"
	if [ "$LATEST_TAG" = "$TAG" ]; then
		echo "已验证 CNB latest 元数据: ${WEB}/${CNB_REPO}/-/releases/latest/download/latest.json -> ${LATEST_TAG}"
	else
		echo "::warning::CNB latest 元数据校验返回 '${LATEST_TAG}'（期望 '${TAG}'），可能存在缓存延迟"
	fi
fi

echo "==> CNB 同步完成: ${WEB}/${CNB_REPO}/-/releases/tag/${TAG}"
