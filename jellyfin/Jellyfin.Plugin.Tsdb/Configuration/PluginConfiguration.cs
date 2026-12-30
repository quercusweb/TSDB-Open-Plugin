using MediaBrowser.Model.Plugins;

namespace Jellyfin.Plugin.Tsdb.Configuration;

public class PluginConfiguration : BasePluginConfiguration
{
    public string ApiKey { get; set; } = string.Empty;

    public bool IncludeAi { get; set; }
}
