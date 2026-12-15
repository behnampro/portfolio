#!/usr/bin/env bash
set -euo pipefail

if [[ $# -lt 3 || $# -gt 6 ]]; then
    echo "Usage: deploy.sh COMMIT PORTFOLIO_IMAGE BLOG_IMAGE [MODE [HEALTH_URLS [GHCR_USERNAME]]]" >&2
    exit 2
fi

commit=$1
portfolio_image=$2
blog_image=$3
mode=${4:-production}
health_urls=${5:-}
registry_user=${6:-}
production_urls='http://127.0.0.1/healthz http://127.0.0.1/blog/healthz'
case "$mode" in
    production) apps=(portfolio blog); health_urls=${health_urls:-$production_urls} ;;
    preview)
        apps=(blog)
        if [[ -n $portfolio_image ]]; then
            apps=(portfolio blog)
        fi
        ;;
    *) echo "Unknown deployment mode: $mode" >&2; exit 2 ;;
esac
if [[ -z $health_urls || $health_urls == *$'\n'* || $health_urls == *$'\r'* ]]; then
    echo "Set VPS_PUBLIC_HEALTH_URLS to a space-delimited list of HTTP health URLs" >&2
    exit 2
fi
read -r -a urls <<< "$health_urls"
if [[ ${#urls[@]} == 0 ]]; then
    echo "Expected at least one health URL" >&2
    exit 2
fi
if [[ $mode == preview && ${#apps[@]} == 2 && ${#urls[@]} -lt 2 ]]; then
    echo "Set health URLs for both the portfolio and the blog" >&2
    exit 2
fi
for url in "${urls[@]}"; do
    if [[ ! $url =~ ^https?://[^[:space:]]+$ ]]; then
        echo "Expected an HTTP or HTTPS health URL" >&2
        exit 2
    fi
done
if [[ ! $commit =~ ^[0-9a-f]{40}$ ]]; then
    echo "Expected a full Git commit SHA" >&2
    exit 2
fi
images=("$blog_image")
if [[ $mode == preview && -z $portfolio_image ]]; then
    # Compose still parses the portfolio service in preview mode.
    portfolio_image=behnaam-portfolio:pending
else
    images+=("$portfolio_image")
fi
for image in "${images[@]}"; do
    if [[ ! $image =~ ^ghcr\.io/[a-z0-9._/-]+@sha256:[0-9a-f]{64}$ ]]; then
        echo "Expected an immutable GHCR image reference" >&2
        exit 2
    fi
done

release_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
export DEPLOY_ROOT
DEPLOY_ROOT=$(cd -- "$release_dir/../.." && pwd)
unset PORTFOLIO_IMAGE BLOG_IMAGE
state_dir="$DEPLOY_ROOT/state"
install -d -m 700 "$state_dir"
exec 9>"$state_dir/deploy.lock"
flock 9

current="$state_dir/current.env"
bootstrap_dir="$DEPLOY_ROOT/bootstrap"
preview_compose="$bootstrap_dir/compose.preview.yaml"
if [[ $mode == preview && ! -r $preview_compose ]]; then
    echo "Missing preview override: $preview_compose" >&2
    exit 2
fi
candidate=$(mktemp "$state_dir/release.XXXXXX")
registry_config=''
trap 'rm -f -- "$candidate"; if [[ -n $registry_config ]]; then rm -rf -- "$registry_config"; fi' EXIT
printf 'RELEASE_SHA=%s\nPORTFOLIO_IMAGE=%s\nBLOG_IMAGE=%s\nDEPLOY_MODE=%s\nDEPLOY_APPS=%s\nPUBLIC_HEALTH_URLS=%s\n' \
    "$commit" "$portfolio_image" "$blog_image" "$mode" "${apps[*]}" "${urls[*]}" > "$candidate"

release_compose() {
    local release_file=$1
    local release_mode=$2
    local release_commit
    shift 2
    IFS='=' read -r _ release_commit < "$release_file"
    if [[ ! $release_commit =~ ^[0-9a-f]{40}$ ]]; then
        echo "Invalid release file: $release_file" >&2
        return 2
    fi
    local files=(--file "$DEPLOY_ROOT/releases/$release_commit/compose.yaml")
    if [[ $release_mode == preview ]]; then
        files+=(--file "$preview_compose")
    fi
    docker compose --env-file "$release_file" "${files[@]}" "$@"
}

verify_health() {
    local url
    local status
    local options
    for url in "$@"; do
        options=(--fail --silent --show-error --retry 5 --retry-all-errors
            --retry-delay 3 --connect-timeout 5 --max-time 10
            --globoff --proto '=http,https' --output /dev/null --write-out '%{http_code}')
        case "$url" in
            http://127.0.0.1/healthz|http://127.0.0.1/blog/healthz)
                options+=(--noproxy 127.0.0.1 --header 'Host: behnaam.pro')
                ;;
        esac
        status=$(curl "${options[@]}" -- "$url") || return 1
        if [[ $status != 200 ]]; then
            echo "$url returned $status" >&2
            return 1
        fi
    done
}

previous_mode=''
previous_apps=()
previous_urls=()
previous_compose=()
if [[ -f $current ]]; then
    previous_mode=$(sed -n 's/^DEPLOY_MODE=//p' "$current")
    previous_mode=${previous_mode:-production}
    previous_compose=(release_compose "$current" "$previous_mode")
    previous_deployed_apps=$(sed -n 's/^DEPLOY_APPS=//p' "$current")
    previous_health_urls=$(sed -n 's/^PUBLIC_HEALTH_URLS=//p' "$current")
    case "$previous_mode" in
        production)
            previous_deployed_apps=${previous_deployed_apps:-portfolio blog}
            if [[ -z $previous_health_urls || $previous_health_urls == 'https://behnaam.pro/healthz https://behnaam.pro/blog/healthz' ]]; then
                previous_health_urls=$production_urls
            fi
            ;;
        preview) previous_deployed_apps=${previous_deployed_apps:-blog} ;;
        *) echo "Invalid deployment mode in $current" >&2; exit 2 ;;
    esac
    case "$previous_deployed_apps" in
        'portfolio blog') previous_apps=(portfolio blog) ;;
        blog) previous_apps=(blog) ;;
        *) echo "Invalid deployment apps in $current" >&2; exit 2 ;;
    esac
    read -r -a previous_urls <<< "$previous_health_urls"
    "${previous_compose[@]}" config --quiet
elif [[ -r $bootstrap_dir/compose.yaml && -r $bootstrap_dir/bootstrap.env && -r $preview_compose ]]; then
    bootstrap=(docker compose --env-file "$bootstrap_dir/bootstrap.env"
        --file "$bootstrap_dir/compose.yaml" --file "$preview_compose")
    running_blog=$("${bootstrap[@]}" ps --status running --quiet blog)
    if [[ -n $running_blog ]]; then
        running_image=$(docker inspect --format '{{.Config.Image}} {{.Image}}' "$running_blog")
        read -r running_ref running_id <<< "$running_image"
        bootstrap_images=$("${bootstrap[@]}" config --images blog)
        if [[ $'\n'$bootstrap_images$'\n' != *$'\n'"$running_ref"$'\n'* ||
              $(docker image inspect --format '{{.Id}}' "$running_ref") != "$running_id" ]]; then
            echo "The bootstrap image no longer matches the running blog" >&2
            exit 1
        fi
        previous_mode=preview
        previous_apps=(blog)
        previous_compose=("${bootstrap[@]}")
        if [[ $mode == preview && ${#apps[@]} == 1 ]]; then
            previous_urls=("${urls[@]}")
        elif [[ $mode == preview ]]; then
            for url in "${urls[@]}"; do
                if [[ ${url%%\?*} == */blog/healthz ]]; then
                    previous_urls+=("$url")
                fi
            done
        fi
    fi
fi

if [[ -n $registry_user ]]; then
    IFS= read -r registry_token
    : "${registry_token:?Missing GHCR token on standard input}"
    registry_config=$(mktemp -d "$state_dir/docker.XXXXXX")
    export DOCKER_CONFIG="$registry_config"
    # A private Docker config keeps credentials out of the user's normal credential store.
    registry_auth=$(printf '%s:%s' "$registry_user" "$registry_token" | base64 | tr -d '\n')
    printf '{"auths":{"ghcr.io":{"auth":"%s"}}}\n' "$registry_auth" > "$DOCKER_CONFIG/config.json"
    unset registry_auth registry_token
fi

# Leave the running applications in place until the images and migrations are ready.
next=(release_compose "$candidate" "$mode")
"${next[@]}" config --quiet
if [[ -z $previous_mode ]]; then
    running_apps=$("${next[@]}" ps --status running --quiet "${apps[@]}")
    if [[ -n $running_apps ]]; then
        echo "Running application has no recorded release or usable bootstrap rollback" >&2
        exit 1
    fi
fi
"${next[@]}" pull "${apps[@]}"
"${next[@]}" up --detach --wait --wait-timeout 100 --no-recreate postgres
for app in "${apps[@]}"; do
    "${next[@]}" run --rm --no-deps -T "$app" migrate --force
done

if "${next[@]}" up --detach --wait --wait-timeout 100 --no-deps "${apps[@]}" \
    && verify_health "${urls[@]}" && mv -f -- "$candidate" "$current"; then
    printf 'Deployed %s in %s mode\n' "$commit" "$mode"
    exit 0
fi

echo "Release $commit failed readiness checks" >&2
if [[ -n $previous_mode ]]; then
    if [[ ${#apps[@]} == 2 && ${#previous_apps[@]} == 1 ]]; then
        "${next[@]}" stop portfolio || echo "Could not stop the candidate portfolio" >&2
    fi
    if "${previous_compose[@]}" up --detach --wait --wait-timeout 100 --no-deps --pull never "${previous_apps[@]}" \
        && verify_health "${previous_urls[@]}"; then
        echo "Restored the previous healthy application release" >&2
    else
        echo "Previous release failed verification and requires investigation" >&2
    fi
else
    "${next[@]}" stop "${apps[@]}"
fi
exit 1
