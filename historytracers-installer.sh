#!/bin/bash

set -eo pipefail

# Detect platform
case "$(uname -s)" in
    Linux)
        PLATFORM="linux"
        PUBLISHER_BIN="historytracers-publisher"
        ;;
    CYGWIN*|MINGW*|MSYS*)
        PLATFORM="msys2"
        PUBLISHER_BIN="historytracers-publisher.exe"

        # Prefer the UCRT64 environment when this MSYS2 installation provides it.
        # UCRT64 is the recommended toolchain on modern MSYS2; switching to it
        # early makes configure/make pick the UCRT64 Go compiler and MinGW-w64
        # C compiler instead of the default MSYS2 ones. When /ucrt64 is missing
        # (or has no toolchain), fall back to the default MSYS2 environment.
        MSYS2_ENV="${MSYSTEM:-MSYS}"
        if [ "$MSYS2_ENV" != "UCRT64" ] && [ -d /ucrt64 ]; then
            if [ -x /ucrt64/bin/x86_64-w64-mingw32-gcc ] \
                || [ -x /ucrt64/bin/gcc ] \
                || [ -x /ucrt64/bin/go.exe ] \
                || [ -x /ucrt64/bin/go ]; then
                export MSYSTEM=UCRT64
                export MINGW_PREFIX=/ucrt64
                export MINGW_CHOST=x86_64-w64-mingw32
                export MINGW_PACKAGE_PREFIX=mingw-w64-ucrt-x86_64
                case ":$PATH:" in
                    *":/ucrt64/bin:"*) ;;
                    *) export PATH="/ucrt64/bin:$PATH" ;;
                esac
                export PKG_CONFIG_PATH="/ucrt64/lib/pkgconfig:/ucrt64/share/pkgconfig${PKG_CONFIG_PATH:+:$PKG_CONFIG_PATH}"
                export ACLOCAL_PATH="/ucrt64/share/aclocal${ACLOCAL_PATH:+:$ACLOCAL_PATH}"
                MSYS2_ENV="UCRT64"
            else
                echo "WARNING: /ucrt64 exists but no UCRT64 toolchain found; using default MSYS2 environment ($MSYS2_ENV)."
            fi
        fi

        # Pin GOROOT to the Go installation that will actually run. When the
        # UCRT64 environment (and therefore its Go) is selected, its GOROOT is
        # forced even if another value was inherited from a different MSYS2
        # environment. Otherwise an inherited GOROOT is kept, since it matches
        # the Go still in use, and a known location is used only when GOROOT is
        # unset.
        if [ "$MSYS2_ENV" = "UCRT64" ] && { [ -x /ucrt64/bin/go.exe ] || [ -x /ucrt64/bin/go ]; }; then
            if [ -d /ucrt64/lib/go ]; then
                export GOROOT="/ucrt64/lib/go"
            else
                unset GOROOT
            fi
        elif [ -z "${GOROOT:-}" ]; then
            for cand in "/c/Program Files/Go" "/c/Go" "/mingw64/lib/go"; do
                if [ -x "$cand/bin/go.exe" ] || [ -x "$cand/bin/go" ]; then
                    export GOROOT="$cand"
                    break
                fi
            done
        fi
        ;;
    *)
        echo "Unknown platform: $(uname -s)"
        exit 1
        ;;
esac

update_submodules() {
    echo "=== Updating submodules ==="
    git submodule update --init --recursive
    echo "=== Submodules updated ==="
}

compile() {
    echo "=== Platform: $PLATFORM${MSYS2_ENV:+ ($MSYS2_ENV)} ==="

    autoreconf -f -i
    echo "=== autoreconf done ==="

    LOCALPATH=$(pwd)
    LOGPATH="/tmp/"
    if [ "$PLATFORM" = "msys2" ]; then
        LOCALPATH=$(cygpath -m "$LOCALPATH")
        LOGPATH=$(cygpath -m "$LOGPATH")
    fi
    CONFIGURE_ARGS=(
        --with-conf-path="packaging/conf/dev.conf"
        --with-src-path="${LOCALPATH}/"
        --with-content-path="${LOCALPATH}/www/"
        --with-log-path="${LOGPATH}"
    )
    if [ "$DISABLE_EDITOR" = "1" ]; then
        CONFIGURE_ARGS+=(--disable-editor)
    fi
    if [ "$DISABLE_VIEWER" = "1" ]; then
        CONFIGURE_ARGS+=(--disable-viewer)
    fi
    ./configure "${CONFIGURE_ARGS[@]}"
    echo "=== configure done ==="

    make clean
    make all
    echo "=== build done ==="

    if [ -f "./build/historytracers-publisher.exe" ]; then
        PUBLISHER_BIN="historytracers-publisher.exe"
    elif [ -f "./build/historytracers-publisher" ]; then
        PUBLISHER_BIN="historytracers-publisher"
    else
        echo "ERROR: publisher binary not found in build/"
        ls -la build/
        exit 1
    fi
    if [ -n "$TARGET_UUID" ]; then
        publish_uuid
        return
    fi

    # Pre-validation: check source dates before running publisher pipeline
    echo "=== pre-validating source dates ==="
    ./build/$PUBLISHER_BIN -checksources -src "${LOCALPATH}/" 2>&1 | tee -a historytracers.log || echo "WARNING: checksources found issues"

    echo "=== pre-validating UUID files across languages ==="
    ./build/$PUBLISHER_BIN -globalangtest -src "${LOCALPATH}/" 2>&1 | tee -a historytracers.log || echo "WARNING: globalangtest found issues"

    if [ "$JS_CHECK" = "1" ]; then
        echo "=== checking JavaScript sources with semgrep/jshunter ==="
        ./build/$PUBLISHER_BIN -jscheck -src "${LOCALPATH}/" 2>&1 | tee -a historytracers.log || echo "WARNING: jscheck found issues"
    fi

#    echo "=== generating gallery index ==="
#    ./build/$PUBLISHER_BIN -gallery -src "${LOCALPATH}/" 2>&1 | tee -a historytracers.log || echo "WARNING: gallery generation found issues"

    ./build/$PUBLISHER_BIN -minify -audiofiles -gedcom -verbose >> historytracers.log 2> >(tee -a historytracers.log >&2)
    echo "=== publisher run complete (see historytracers.log) ==="
}

# Publish only the group of files of one UUID (lang/??-??/<uuid>.json,
# smGame/smartphone, js/<uuid>.js, lang/sources/<uuid>.json from the database,
# csv and gedcom) on top of the content already published in www/. The global
# steps (checksources, globalangtest, -audiofiles and -gedcom) are skipped, so
# run the installer without --uuid after changing shared files or when the
# CSV/GEDCOM exports must be regenerated.
publish_uuid() {
    echo "=== validating UUID $TARGET_UUID across languages ==="
    ./build/$PUBLISHER_BIN -langtest "en-US:${TARGET_UUID}" -src "${LOCALPATH}/" 2>&1 | tee -a historytracers.log || echo "WARNING: langtest found issues"

    if [ "$JS_CHECK" = "1" ]; then
        echo "=== checking JavaScript sources with semgrep/jshunter ==="
        ./build/$PUBLISHER_BIN -jscheck -src "${LOCALPATH}/" 2>&1 | tee -a historytracers.log || echo "WARNING: jscheck found issues"
    fi

    ./build/$PUBLISHER_BIN -minify -uuid "$TARGET_UUID" -verbose >> historytracers.log 2> >(tee -a historytracers.log >&2)
    echo "=== publisher run for UUID $TARGET_UUID complete (see historytracers.log) ==="
}

usage() {
    echo "Usage: $0 [--update-submodules|-u] [--disable-editor] [--disable-viewer] [--jscheck|-j] [--uuid <UUID>|<UUID>]"
}

set_target_uuid() {
    if ! [[ "$1" =~ $UUID_RE ]]; then
        echo "Invalid UUID: $1"
        usage
        exit 1
    fi
    if [ -n "$TARGET_UUID" ] && [ "$TARGET_UUID" != "${1,,}" ]; then
        echo "Only one UUID can be given."
        usage
        exit 1
    fi
    TARGET_UUID="${1,,}"
}

DISABLE_EDITOR=0
DISABLE_VIEWER=0
JS_CHECK=0
TARGET_UUID=""
UUID_RE='^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$'

while [ $# -gt 0 ]; do
    arg="$1"
    case "$arg" in
        --update-submodules|-u)
            update_submodules
            ;;
        --disable-editor)
            DISABLE_EDITOR=1
            ;;
        --disable-viewer)
            DISABLE_VIEWER=1
            ;;
        --jscheck|-j)
            JS_CHECK=1
            ;;
        --uuid)
            if [ $# -lt 2 ]; then
                echo "Missing value for --uuid"
                usage
                exit 1
            fi
            shift
            set_target_uuid "$1"
            ;;
        --uuid=*)
            set_target_uuid "${arg#--uuid=}"
            ;;
        *)
            if [[ "$arg" =~ $UUID_RE ]]; then
                set_target_uuid "$arg"
            else
                echo "Unknown option: $arg"
                usage
                exit 1
            fi
            ;;
    esac
    shift
done

compile
