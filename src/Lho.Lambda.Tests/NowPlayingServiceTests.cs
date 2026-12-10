using Lho.Lambda.Services;
using Xunit;

namespace Lho.Lambda.Tests;

public class NowPlayingServiceTests
{
    [Fact]
    public async Task NowPlayingReturnsEmptyOkViewModel()
    {
        var result = await new NowPlayingService().HandleNowPlaying();
        var response = result.Response;

        Assert.Equal("disabled", result.Provider);
        Assert.False(response.IsPlaying);
        Assert.False(response.Maintenance);
        Assert.Equal(200, response.Status);
        Assert.Equal("", response.Album);
        Assert.Equal("", response.AlbumImageUrl);
        Assert.Equal("", response.Artist);
        Assert.Equal("", response.SongUrl);
        Assert.Equal("", response.Title);
    }
}
