using System.Net;
using System.Text.Json;
using Amazon.Lambda.APIGatewayEvents;
using Lho.Lambda.Functions;
using Lho.Lambda.RuntimeConfiguration;
using Xunit;

namespace Lho.Lambda.Tests;

public class ApiFunctionTests
{
    [Fact]
    public async Task MissingRouteReturnsNotFound()
    {
        var function = new ApiFunction();

        var response = await function.FunctionHandler(CreateRequest("/api/missing"), new TestLambdaContext());

        Assert.Equal((int)HttpStatusCode.NotFound, response.StatusCode);
        Assert.Equal("Not Found", JsonDocument.Parse(response.Body).RootElement.GetProperty("error").GetString());
    }

    [Fact]
    public async Task NowPlayingReturnsEmptyOkWithoutCallingLastFm()
    {
        var response = await new ApiFunction(new RuntimeConfig()).FunctionHandler(
          CreateRequest("/api/now-playing"),
          new TestLambdaContext());
        var body = JsonDocument.Parse(response.Body).RootElement;

        Assert.Equal((int)HttpStatusCode.OK, response.StatusCode);
        Assert.False(body.GetProperty("isPlaying").GetBoolean());
        Assert.Equal(200, body.GetProperty("status").GetInt32());
        Assert.Equal("", body.GetProperty("title").GetString());
        Assert.Equal("", body.GetProperty("artist").GetString());
    }

    [Fact]
    public async Task RecentTracksReturnsEmptyWithoutCallingLastFm()
    {
        var response = await new ApiFunction(new RuntimeConfig()).FunctionHandler(
          CreateRequest("/api/recent-tracks", rawQueryString: "limit=10"),
          new TestLambdaContext());
        var tracks = JsonDocument.Parse(response.Body).RootElement.GetProperty("tracks");

        Assert.Equal((int)HttpStatusCode.OK, response.StatusCode);
        Assert.Equal(0, tracks.GetArrayLength());
    }

    [Theory]
    [InlineData("/api/health", "GET")]
    [InlineData("/api/health", "HEAD")]
    [InlineData("/api/version", "GET")]
    public async Task ApiHealthAndVersionRoutesReturnOk(string path, string method)
    {
        var function = new ApiFunction();

        var response = await function.FunctionHandler(CreateRequest(path, method), new TestLambdaContext());

        Assert.Equal((int)HttpStatusCode.OK, response.StatusCode);
    }

    [Fact]
    public async Task TopTracksReturnsEmptyWithoutCallingLastFm()
    {
        var response = await new ApiFunction(new RuntimeConfig()).FunctionHandler(
          CreateRequest("/api/top-tracks", rawQueryString: "time_range=short_term&limit=5"),
          new TestLambdaContext());
        var tracks = JsonDocument.Parse(response.Body).RootElement.GetProperty("tracks");

        Assert.Equal((int)HttpStatusCode.OK, response.StatusCode);
        Assert.Equal(0, tracks.GetArrayLength());
    }

    private static APIGatewayHttpApiV2ProxyRequest CreateRequest(
      string path,
      string method = "GET",
      string rawQueryString = "")
    {
        return new APIGatewayHttpApiV2ProxyRequest
        {
            RawPath = path,
            RawQueryString = rawQueryString,
            RequestContext = new APIGatewayHttpApiV2ProxyRequest.ProxyRequestContext
            {
                Http = new APIGatewayHttpApiV2ProxyRequest.HttpDescription
                {
                    Method = method,
                    Path = path
                }
            }
        };
    }

}
