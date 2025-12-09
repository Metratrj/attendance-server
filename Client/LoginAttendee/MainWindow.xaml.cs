using System.Text;
using System.Windows;
using System.Windows.Controls;
using System.Windows.Data;
using System.Windows.Documents;
using System.Windows.Input;
using System.Windows.Media;
using System.Windows.Media.Imaging;
using System.Windows.Navigation;
using System.Windows.Shapes;
using Grpc.Net.Client;
using Microsoft.Extensions.Logging;

namespace LoginAttendee;

/// <summary>
/// Interaction logic for MainWindow.xaml
/// </summary>
public partial class MainWindow : Window
{
    public MainWindow()
    {
        InitializeComponent();
    }

    private void LoginButton_OnClick(object sender, RoutedEventArgs e)
    {
        using var channel = GrpcChannel.ForAddress("http://localhost:50051");
        var client = new AttendanceService.AttendanceServiceClient(channel);
        
        try
        {
            var login_request = new LoginRequest();
            login_request.Username = "testuser";
            login_request.Password = "SecurePassword123!";
            var response = client.Login(login_request);
            Console.WriteLine($"Response : {response.Success}\t{response.SessionToken}");
            
        }
        catch (Exception exception)
        {
                Console.WriteLine(exception);
                throw;
        }
    }
}