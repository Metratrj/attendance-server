using Grpc.Net.Client;
using System.Net.Http;
using System.Threading.Tasks;
using System;

namespace LoginAttendee;

public class LoginService
{
    public async Task<Session?> LoginAsync(LoginArgs args)
    {
        var handler = new HttpClientHandler();
        
        // T007: Handle insecure flag
        if (args.Insecure)
        {
            handler.ServerCertificateCustomValidationCallback = 
                HttpClientHandler.DangerousAcceptAnyServerCertificateValidator;
        }

        var channelOptions = new GrpcChannelOptions
        {
            HttpHandler = handler
        };

        var address = args.ServerAddress;
        // Assume https if not specified, as we mandate TLS
        if (!address.StartsWith("http", StringComparison.OrdinalIgnoreCase))
        {
            address = "https://" + address;
        }

        using var channel = GrpcChannel.ForAddress(address, channelOptions);
        // T008: Use generated stubs
        var client = new AttendanceService.AttendanceServiceClient(channel);

        try 
        {
            var request = new LoginRequest
            {
                Username = args.Username,
                Password = args.Password
            };

            var response = await client.LoginAsync(request);
            
            if (response.Success)
            {
                return new Session { Token = response.SessionToken };
            }
            return null;
        }
        catch (Exception ex)
        {
             Console.Error.WriteLine($"Connection error: {ex.Message}");
             return null;
        }
    }
}
