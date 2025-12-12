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
    private readonly LoginService _loginService;   
    
    public MainWindow()
    {
        InitializeComponent();
        _loginService = new LoginService();
    }

    private async void LoginButton_OnClick(object sender, RoutedEventArgs e)
    {
        try
        {
            var session = await _loginService.LoginAsync(new LoginArgs()
                { Insecure = true, Username = Username.Text, Password = Password.Password, IsHelp = false, ServerAddress = "https://localhost:50051"});

            if (session != null)
                Console.WriteLine($"Session {session?.Token}");            
   
            
        }
        catch (Exception err)
        {
            Console.WriteLine(err.Message);
        }
    }
}