using Aspire.Hosting;
using Aspire.Hosting.ApplicationModel;
using Aspire.Hosting.Go;
using Microsoft.Extensions.DependencyInjection;
using Microsoft.Extensions.Diagnostics.HealthChecks;
using Microsoft.Extensions.Logging;

var publication = args is [("X3-01" or "X3-03" or "X3-04" or "X3-05" or "X3-06" or "X3-07" or "X3-08"),
    ("local" or "shared"), ("individual" or "organization"), "default"]
    or ["X3-02", ("local" or "shared"), ("individual" or "organization"), ("repository" or "installation")];
var replay = args is [_, ("local" or "shared"), ("individual" or "organization"), _]
    && System.Text.RegularExpressions.Regex.IsMatch(args[0], @"\A[IECJRP]0[1-8]\z")
    && System.Text.RegularExpressions.Regex.IsMatch(args[3], @"\A[a-z0-9_-]{1,32}\z");
var recovery = args is [("X5-01" or "X5-02" or "X5-03" or "X5-04" or "X5-05" or "X5-06"
    or "X5-07" or "X5-08"), ("local" or "shared"), ("individual" or "organization")];
var persistent = recovery || replay || publication || args is [("X2-01" or "X2-02" or "X2-03" or "X2-04" or "X2-05" or "X2-06"
    or "X2-07" or "X2-08"), ("local" or "shared"), ("individual" or "organization")];
var key = persistent ? "X2_RUN" : "X1_RUN";
var run = Environment.GetEnvironmentVariable(key);
if (run is not { Length: 16 } || !run.All(char.IsAsciiHexDigitLower)
    || !persistent && args is not [("X1-01" or "X1-05" or "X1-06" or "X1-07" or "X1-08"), ("local" or "shared")])
    return 2;

var builder = DistributedApplication.CreateBuilder(new DistributedApplicationOptions
{
    DisableDashboard = true
});
builder.Services.AddLogging(log => log.ClearProviders());

IResourceBuilder<GoAppResource> Probe(string role, int port = 0)
{
    var resource = builder.AddGoApp(role, persistent ? "/src/x2" : "/src/lab");
    // The same prebuilt probe runs under both launchers. Never invoke go run.
#pragma warning disable ASPIREEXTENSION001 // Pinned Aspire 17 launch prefix API, covered by process inspection.
    resource.WithCommand(persistent ? "/x2" : "/lab")
        .WithLaunchToolArgs(ctx => ctx.Args.Clear())
#pragma warning restore ASPIREEXTENSION001
        .WithAppArgs(persistent ? args : new[] { "probe", role, args[0], args[1] })
        .WithEnvironment(key, run);
    if (port != 0)
    {
        var url = $"http://127.0.0.1:{port}/ready/{args[1]}/{args[0]}/{role}/{run}";
        builder.Services.AddHealthChecks().AddAsyncCheck(role, async cancel =>
        {
            using var client = new HttpClient { Timeout = TimeSpan.FromSeconds(1) };
            using var response = await client.GetAsync(url, cancel);
            return response.StatusCode == System.Net.HttpStatusCode.NoContent
                ? HealthCheckResult.Healthy() : HealthCheckResult.Unhealthy();
        });
        resource.WithHealthCheck(role);
    }
    return resource;
}

if (persistent)
{
    Probe("coordinator");
}
else
{
    var storage = Probe("storage", 18081);
    var peer = Probe("peer", 18082).WaitFor(storage);
    Probe("driver").WaitFor(peer);
}
await using var app = builder.Build();
// WaitFor can keep StartAsync pending while storage reports a stale schema.
var startup = app.StartAsync();
if (args[0] == "X1-05")
{
    while (!File.Exists("/tmp/x1-stale"))
        await Task.Delay(100);
    await Task.Delay(3000);
    if (startup.IsFaulted || startup.IsCanceled) await startup;
    File.WriteAllText("/tmp/x1-timeout", "blocked");
}
await startup;
await Task.Delay(Timeout.Infinite);
return 0;
