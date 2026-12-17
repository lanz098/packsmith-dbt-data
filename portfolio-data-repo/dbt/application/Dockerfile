# dbt Fusion ships as a static binary rather than a Python package, so this is a
# plain Debian image plus the official installer -- not a dbt-core base image.
FROM debian:bookworm-slim

# Pinned deliberately: Fusion is a preview and `latest` changes behaviour
# between releases. Keep in step with DBT_VERSION in
# .github/workflows/dbt-build.yml and the version the team runs locally.
ARG DBT_VERSION=2.0.0-preview.218

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates curl \
    && rm -rf /var/lib/apt/lists/*

# Two concessions to running the installer non-interactively, both cosmetic to
# it and neither affecting the installed binary:
#
#   SHELL= -- it runs under `set -u` and reads $SHELL to pick a shell rc file to
#   extend PATH. There is no login shell in a build, so unset $SHELL aborts it.
#
#   || true -- having found no rc file to write to, it reports "Failed to
#   identify config file" and exits 1 even though the binary installed fine.
#
# `dbt --version` is therefore the real gate: it fails the build if the install
# genuinely did not work. /usr/local/bin is already on PATH.
RUN curl -fsSL https://public.cdn.getdbt.com/fs/install/install.sh \
    | SHELL=/bin/sh sh -s -- --version "${DBT_VERSION}" --to /usr/local/bin \
    || true; \
    dbt --version

WORKDIR /dbt
COPY . /dbt

# See the comment in docker/profiles.yml for why the profile is not at the
# project root.
ENV DBT_PROFILES_DIR=/etc/dbt
RUN mkdir -p /etc/dbt && cp docker/profiles.yml /etc/dbt/profiles.yml

# Resolve packages at build time so a run needs nothing from the network except
# BigQuery itself.
RUN dbt deps

# `build` runs models then their tests in DAG order, so a failing test stops its
# own subtree rather than the whole run. Override with `dbt run`, `dbt test`, or
# a selector through the Cloud Run job's args.
ENTRYPOINT ["dbt"]
CMD ["build"]
