FROM mcr.microsoft.com/dotnet/sdk:10.0.302@sha256:72dd743782f2ae7e5476fd64f6a460045e3998dc862218b80e6944cba79a01b0 AS build
ENV DOTNET_CLI_TELEMETRY_OPTOUT=1 DOTNET_NOLOGO=1 ASPIRE_CLI_TELEMETRY_OPTOUT=1
WORKDIR /src
COPY Lab.csproj packages.lock.json ./
RUN dotnet restore --locked-mode
ADD --checksum=sha256:57fdc8b44270efdc6d262d5ab424da5f570477cbe1d4573699a8093d87d53687 https://github.com/microsoft/aspire/releases/download/v17.0.2/aspire-cli-linux-arm64-17.0.2.tar.gz /bundle.tar.gz
RUN mkdir /opt/aspire && tar -xzf /bundle.tar.gz -C /opt/aspire
ENV PATH="/opt/aspire:${PATH}"
COPY Program.cs ./
COPY lab/go.mod lab/
RUN --network=none dotnet build --no-restore -c Release && chmod 755 /opt/bundle/dcp/dcp
COPY probe /lab
ENV HOME=/tmp DOTNET_CLI_HOME=/tmp
USER 1654:1654

# X2 adds only a private, socket-only PostgreSQL installation and the Go lab.
FROM postgres:17-alpine@sha256:dc17045ccfd343b49600570ea734b9c4991cf1c3f3302e67df51e3b402dd55c4 AS pg
FROM build AS x2
USER root
COPY --from=pg /lib/ld-musl-aarch64.so.1 /lib/ld-musl-aarch64.so.1
COPY --from=pg /usr/lib/ /pg/lib/
COPY --from=pg /usr/share/icu/ /usr/share/icu/
COPY --from=pg /usr/local/ /usr/local/
RUN --network=none echo '/pg/lib:/lib:/usr/local/lib' > /etc/ld-musl-aarch64.path && postgres --version
COPY x2/go.mod /src/x2/
COPY x2-service /x2
COPY x2-fixture.json start-x2 /
USER 1654:1654

# Keep the default X1 image free of X2 dependencies.
FROM build AS x1
