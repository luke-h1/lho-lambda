using Amazon.Lambda.APIGatewayEvents;
using Amazon.Lambda.Core;
using Lho.Lambda.Models;
using Lho.Lambda.Observability;
using Lho.Lambda.RuntimeConfiguration;
using Lho.Lambda.Services;
using Lho.Lambda.Utils;

namespace Lho.Lambda.Functions;

public class ApiFunction(RuntimeConfig runtimeConfig)
{

    public ApiFunction()
      : this(RuntimeConfig.Current)
    {

    }

    public async Task<APIGatewayHttpApiV2ProxyResponse> FunctionHandler(
      APIGatewayHttpApiV2ProxyRequest request,
      ILambdaContext ctx
    )
    {
        var method = request.RequestContext?.Http?.Method ?? "GET";
        var path = NormalisePath(request.RawPath);
        var consumer = Consumers.Normalise(GetHeaderValue(request.Headers, "x-consumer"));

        await using var invocation = LambdaInvocation.Begin(
          ctx,
          new InvocationDescriptor("api", path, method, consumer),
          runtimeConfig.Observability);

        APIGatewayHttpApiV2ProxyResponse response;

        try
        {
            response = !IsSupportedMethod(method, path)
                ? ResponseBuilder.ErrorResponse(404, "Not Found")
                : path switch
                {
                    "/api/health" => ResponseBuilder.CreateResponse(new HealthResponse("OK"), includeCacheControl: false),
                    "/api/version" => ResponseBuilder.CreateResponse(BuildVersionResponse(), includeCacheControl: false),
                    "/api/now-playing" => await HandleNowPlaying(invocation),
                    "/api/recent-tracks" => EmptyRecentTracks(),
                    "/api/top-tracks" => EmptyTopTracks(),
                    _ => ResponseBuilder.ErrorResponse(404, "Not Found")
                };
        }
        catch (Exception exception)
        {
            response = ResponseBuilder.ErrorResponse(500, "Internal Server Error");
            await invocation.RecordFailureAsync(exception);
        }

        await invocation.CompleteAsync(response.StatusCode);
        return response;
    }


    private async Task<APIGatewayHttpApiV2ProxyResponse> HandleNowPlaying(
      LambdaInvocation invocation)
    {
        var service = new NowPlayingService();
        var result = await service.HandleNowPlaying();
        invocation.SetProvider(result.Provider);

        return ResponseBuilder.CreateResponse(result.Response, revalidateSeconds: 3);
    }

    private static APIGatewayHttpApiV2ProxyResponse EmptyRecentTracks()
    {
        return ResponseBuilder.CreateResponse(new RecentTracksApiResponse([]), revalidateSeconds: 30);
    }

    private static APIGatewayHttpApiV2ProxyResponse EmptyTopTracks()
    {
        return ResponseBuilder.CreateResponse(new TopTracksApiResponse([]), revalidateSeconds: 300);
    }

    private VersionResponse BuildVersionResponse()
    {
        return new VersionResponse(
          Version: runtimeConfig.Deployment.Version,
          DeployedAt: runtimeConfig.Deployment.DeployedAt,
          DeployedBy: runtimeConfig.Deployment.DeployedBy,
          GitSha: runtimeConfig.Deployment.GitSha);
    }

    private static readonly string[] KnownStages = ["/test", "/staging", "/live", "/prod"];

    private static string NormalisePath(string? rawPath)
    {
        var path = string.IsNullOrEmpty(rawPath) ? "/" : rawPath;

        foreach (var stage in KnownStages)
        {
            if (path.StartsWith(stage + "/", StringComparison.Ordinal))
            {
                path = path[stage.Length..];
                break;
            }

            if (string.Equals(path, stage, StringComparison.Ordinal))
            {
                path = "/";
                break;
            }
        }

        if (!path.StartsWith("/invoke", StringComparison.Ordinal))
        {
            return path;
        }

        path = path[7..];
        return path switch
        {
            "" => "/",
            _ when path.StartsWith('/') => path,
            _ => "/" + path
        };
    }

    private static string? GetHeaderValue(IDictionary<string, string>? headers, string key)
    {
        if (headers is null)
        {
            return null;
        }

        foreach (var (headerKey, value) in headers)
        {
            if (string.Equals(headerKey, key, StringComparison.OrdinalIgnoreCase))
            {
                return value;
            }
        }

        return null;
    }

    private static bool IsSupportedMethod(string method, string path)
    {
        if (string.Equals(method, "GET", StringComparison.OrdinalIgnoreCase))
        {
            return true;
        }

        return string.Equals(method, "HEAD", StringComparison.OrdinalIgnoreCase) && path == "/api/health";
    }
}
