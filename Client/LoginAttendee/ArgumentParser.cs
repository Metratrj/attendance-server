namespace LoginAttendee;

public class LoginArgs
{
    public string Username { get; set; } = string.Empty;
    public string Password { get; set; } = string.Empty;
    public bool Insecure { get; set; }
    public string ServerAddress { get; set; } = "localhost:50051";
    public bool IsHelp { get; set; }
}

public static class ArgumentParser
{
    public static LoginArgs Parse(string[] args)
    {
        var result = new LoginArgs();
        for (int i = 0; i < args.Length; i++)
        {
            switch (args[i])
            {
                case "--user":
                    if (i + 1 < args.Length) result.Username = args[++i];
                    break;
                case "--pass":
                    if (i + 1 < args.Length) result.Password = args[++i];
                    break;
                case "--server":
                    if (i + 1 < args.Length) result.ServerAddress = args[++i];
                    break;
                case "--insecure":
                    result.Insecure = true;
                    break;
                case "--help":
                    result.IsHelp = true;
                    break;
            }
        }
        return result;
    }
}
