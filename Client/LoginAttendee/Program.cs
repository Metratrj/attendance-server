using System;
using System.Runtime.CompilerServices;
using System.Threading.Tasks;
using System.Text.Json;

namespace LoginAttendee;

public class Program
{
    [STAThread]
    public static void Main(string[] args)
    {
        OldMain(args).GetAwaiter().GetResult();
    }

    public static async Task OldMain(string[] args)
    {
        try 
        {
            var loginArgs = ArgumentParser.Parse(args);

            // Check if explicit CLI args are provided
            if (!string.IsNullOrEmpty(loginArgs.Username) && !string.IsNullOrEmpty(loginArgs.Password))
            {
                var service = new LoginService();
                var session = await service.LoginAsync(loginArgs);

                var result = new 
                {
                    success = session != null && !string.IsNullOrEmpty(session.Token),
                    session_token = session?.Token
                };

                var json = JsonSerializer.Serialize(result, new JsonSerializerOptions { WriteIndented = true });
                Console.WriteLine(json);
            }
            else
            {
                // GUI Mode
                var app = new App();
                app.InitializeComponent();
                app.Run();
            }
        }
        catch (Exception ex)
        {
            var errorResult = new { success = false, error = ex.Message };
            var json = JsonSerializer.Serialize(errorResult, new JsonSerializerOptions { WriteIndented = true });
            Console.WriteLine(json);
        }
    }
}