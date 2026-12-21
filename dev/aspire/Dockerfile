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
