using Xunit;
using LoginAttendee;

namespace LoginAttendee.Tests;

public class ArgumentParserTests
{
    [Fact]
    public void Parse_DefaultArgs_ReturnsDefaults()
    {
        var result = ArgumentParser.Parse(Array.Empty<string>());
        Assert.Empty(result.Username);
        Assert.Empty(result.Password);
        Assert.Equal("localhost:50051", result.ServerAddress);
        Assert.False(result.Insecure);
    }

    [Fact]
    public void Parse_ValidArgs_ReturnsParsedValues()
    {
        var args = new[] { "--user", "testuser", "--pass", "secret", "--server", "127.0.0.1:9090", "--insecure" };
        var result = ArgumentParser.Parse(args);
        Assert.Equal("testuser", result.Username);
        Assert.Equal("secret", result.Password);
        Assert.Equal("127.0.0.1:9090", result.ServerAddress);
        Assert.True(result.Insecure);
    }

    [Fact]
    public void Parse_HelpArg_ReturnsIsHelp()
    {
        var result = ArgumentParser.Parse(new[] { "--help" });
        Assert.True(result.IsHelp);
    }
}
