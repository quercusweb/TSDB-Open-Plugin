using System.Globalization;
using System.Net;
using System.Net.Http.Headers;
using System.Text.Json;
using System.Text.Json.Serialization;
using System.Text.RegularExpressions;
using Jellyfin.Plugin.Tsdb.Configuration;
using MediaBrowser.Common.Net;
using MediaBrowser.Controller.Entities.TV;
using MediaBrowser.Controller.Library;
using MediaBrowser.Controller.Providers;
using MediaBrowser.Controller.Subtitles;
using MediaBrowser.Model.Entities;
using MediaBrowser.Model.Providers;

namespace Jellyfin.Plugin.Tsdb;

public partial class TsdbSubtitleProvider : ISubtitleProvider
{
    private const string Base = "https://api.thesubtitledb.org";

    private static readonly string[] Formats = ["srt", "ass", "ssa", "vtt"];

    private readonly IHttpClientFactory _http;
    private readonly ILibraryManager _library;

    public TsdbSubtitleProvider(IHttpClientFactory http, ILibraryManager library)
    {
        _http = http;
        _library = library;
    }

    public string Name => "TheSubtitleDB";

    public IEnumerable<VideoContentType> SupportedMediaTypes => [VideoContentType.Movie, VideoContentType.Episode];

    private static PluginConfiguration Config => Plugin.Instance?.Configuration ?? new PluginConfiguration();

    public async Task<IEnumerable<RemoteSubtitleInfo>> Search(SubtitleSearchRequest request, CancellationToken cancellationToken)
    {
        var lang = ApiLanguage(request);
        var query = "?limit=100&lang=" + Uri.EscapeDataString(lang);
        var result = await Lookup(request, query, cancellationToken).ConfigureAwait(false);
        if (result?.Subtitles?.Items is not { } items)
        {
            return [];
        }

        var name = Path.GetFileNameWithoutExtension(request.MediaPath);
        var file = Tokens(name);
        // Last word of the name is the release group, the best hint for matching timing.
        var group = name.Split(['.', ' ', '_', '-', '[', ']', '(', ')'], StringSplitOptions.RemoveEmptyEntries)
            .LastOrDefault()?.ToLowerInvariant() ?? string.Empty;

        return items
            .Where(s => s.Language == lang && Formats.Contains(s.Format) && (Config.IncludeAi || s.Ai is null))
            .Where(s => SubId(s.DownloadUrl) is not null)
            .Where(s => !request.IsPerfectMatch || SameRelease(name, s.ReleaseName))
            .OrderBy(s => s.HearingImpaired)
            .ThenByDescending(s => Tokens(s.ReleaseName).Contains(group))
            .ThenByDescending(s => Tokens(s.ReleaseName).Count(file.Contains))
            .ThenByDescending(s => s.Cues)
            .Select(s => new RemoteSubtitleInfo
            {
                Id = string.Join('.', s.Format, request.Language, s.HearingImpaired ? "1" : "0", SubId(s.DownloadUrl)),
                ProviderName = Name,
                Name = string.IsNullOrWhiteSpace(s.ReleaseName) ? result.Title?.Name : s.ReleaseName,
                Format = s.Format,
                ThreeLetterISOLanguageName = request.Language,
                Author = s.Uploader,
                FrameRate = s.Fps,
                HearingImpaired = s.HearingImpaired,
                AiTranslated = s.Ai == "translated",
                MachineTranslated = s.Ai is not null,
                IsHashMatch = false
            })
            .ToList();
    }

    public async Task<SubtitleResponse> GetSubtitles(string id, CancellationToken cancellationToken)
    {
        var parts = id.Split('.', 4);
        if (parts.Length != 4 || !Formats.Contains(parts[0]) || !IdRegex().IsMatch(parts[3]))
        {
            throw new ArgumentException("Invalid subtitle id", nameof(id));
        }

        using var response = await Send(Base + "/get/" + parts[3] + "?remove_watermark=true", cancellationToken).ConfigureAwait(false);
        response.EnsureSuccessStatusCode();
        var stream = new MemoryStream();
        await response.Content.CopyToAsync(stream, cancellationToken).ConfigureAwait(false);
        stream.Position = 0;

        return new SubtitleResponse
        {
            Format = parts[0],
            Language = parts[1],
            IsHearingImpaired = parts[2] == "1",
            Stream = stream
        };
    }

    private async Task<TsdbLookup?> Lookup(SubtitleSearchRequest request, string query, CancellationToken cancellationToken)
    {
        var isEpisode = request.ContentType == VideoContentType.Episode;
        IReadOnlyDictionary<string, string>? ids = request.ProviderIds;
        var suffix = string.Empty;

        if (isEpisode)
        {
            // The request carries episode ids: the series ids are needed.
            ids = (_library.FindByPath(request.MediaPath, false) as Episode)?.Series?.ProviderIds;
            if (request.ParentIndexNumber is null || request.IndexNumber is null)
            {
                ids = null;
            }
            else
            {
                suffix = string.Format(CultureInfo.InvariantCulture, "/season/{0}/episode/{1}", request.ParentIndexNumber, request.IndexNumber);
            }
        }

        if (ids is not null)
        {
            if (ids.TryGetValue(MetadataProvider.Imdb.ToString(), out var imdb) && !string.IsNullOrEmpty(imdb))
            {
                var found = await Get(Base + "/v1/by-imdb/" + Uri.EscapeDataString(imdb) + suffix + query, cancellationToken).ConfigureAwait(false);
                if (found is not null)
                {
                    return found;
                }
            }

            if (ids.TryGetValue(MetadataProvider.Tmdb.ToString(), out var tmdb) && !string.IsNullOrEmpty(tmdb))
            {
                var kind = isEpisode ? "tv/" : "movie/";
                var found = await Get(Base + "/v1/by-tmdb/" + kind + Uri.EscapeDataString(tmdb) + suffix + query, cancellationToken).ConfigureAwait(false);
                if (found is not null)
                {
                    return found;
                }
            }
        }

        // Fall back to the file name, only when the match is credible.
        var release = Uri.EscapeDataString(Path.GetFileNameWithoutExtension(request.MediaPath));
        var guess = await Get(Base + "/v1/by-releasename" + query + "&release=" + release, cancellationToken).ConfigureAwait(false);
        var credible = guess?.Match?.Score >= 0.6
            && (guess.Title?.MediaType == "movie") != isEpisode
            && (isEpisode || request.ProductionYear is null || guess.Title?.Year is null
                || Math.Abs(request.ProductionYear.Value - guess.Title.Year.Value) <= 1);
        return credible ? guess : null;
    }

    private async Task<TsdbLookup?> Get(string url, CancellationToken cancellationToken)
    {
        using var response = await Send(url, cancellationToken).ConfigureAwait(false);
        if (response.StatusCode == HttpStatusCode.NotFound)
        {
            return null;
        }

        response.EnsureSuccessStatusCode();
        var body = await response.Content.ReadAsStreamAsync(cancellationToken).ConfigureAwait(false);
        return await JsonSerializer.DeserializeAsync<TsdbLookup>(body, cancellationToken: cancellationToken).ConfigureAwait(false);
    }

    private async Task<HttpResponseMessage> Send(string url, CancellationToken cancellationToken)
    {
        using var message = new HttpRequestMessage(HttpMethod.Get, url);
        if (!string.IsNullOrWhiteSpace(Config.ApiKey))
        {
            message.Headers.Authorization = new AuthenticationHeaderValue("Bearer", Config.ApiKey.Trim());
        }

        return await _http.CreateClient(NamedClient.Default).SendAsync(message, cancellationToken).ConfigureAwait(false);
    }

    private static string ApiLanguage(SubtitleSearchRequest request)
    {
        if (string.Equals(request.Language, "pob", StringComparison.OrdinalIgnoreCase))
        {
            return "pb";
        }

        return string.IsNullOrEmpty(request.TwoLetterISOLanguageName)
            ? request.Language
            : request.TwoLetterISOLanguageName.ToLowerInvariant();
    }

    private static readonly char[] Separators = [' ', '.', '_', '-', '[', ']', '(', ')', '+'];

    // TSDB has no file hash matching, so "perfect match" means the same release name as the file,
    // ignoring case, punctuation and the year. Short names such as "Title (2010)" never qualify.
    private static bool SameRelease(string fileName, string? releaseNames)
    {
        var file = Words(fileName);
        return file.Length >= 3
            && (releaseNames ?? string.Empty).Split(['\r', '\n'], StringSplitOptions.RemoveEmptyEntries)
                .Any(line => Words(line).SequenceEqual(file));
    }

    private static string[] Words(string value) =>
        value.ToLowerInvariant()
            .Split(Separators, StringSplitOptions.RemoveEmptyEntries)
            .Where(w => !YearRegex().IsMatch(w))
            .ToArray();

    private static HashSet<string> Tokens(string? value) =>
        (value ?? string.Empty).ToLowerInvariant()
            .Split([.. Separators, '\r', '\n'], StringSplitOptions.RemoveEmptyEntries)
            .ToHashSet();

    [GeneratedRegex("^(19|20)[0-9]{2}$")]
    private static partial Regex YearRegex();

    private static string? SubId(string? url)
    {
        if (url is null || !url.StartsWith(Base + "/get/", StringComparison.Ordinal))
        {
            return null;
        }

        var id = url[(Base.Length + 5)..].Split('?')[0];
        return IdRegex().IsMatch(id) ? id : null;
    }

    [GeneratedRegex("^[A-Za-z0-9_-]+$")]
    private static partial Regex IdRegex();

    private sealed record TsdbMatch([property: JsonPropertyName("score")] double Score);

    private sealed record TsdbTitle(
        [property: JsonPropertyName("name")] string? Name,
        [property: JsonPropertyName("media_type")] string? MediaType,
        [property: JsonPropertyName("year")] int? Year);

    private sealed record TsdbSubtitle(
        [property: JsonPropertyName("language")] string Language,
        [property: JsonPropertyName("format")] string Format,
        [property: JsonPropertyName("cues")] int Cues,
        [property: JsonPropertyName("release_name")] string? ReleaseName,
        [property: JsonPropertyName("hearing_impaired")] bool HearingImpaired,
        [property: JsonPropertyName("ai")] string? Ai,
        [property: JsonPropertyName("uploader")] string? Uploader,
        [property: JsonPropertyName("fps")] float? Fps,
        [property: JsonPropertyName("download_url")] string DownloadUrl);

    private sealed record TsdbPage([property: JsonPropertyName("items")] List<TsdbSubtitle>? Items);

    private sealed record TsdbLookup(
        [property: JsonPropertyName("match")] TsdbMatch? Match,
        [property: JsonPropertyName("title")] TsdbTitle? Title,
        [property: JsonPropertyName("subtitles")] TsdbPage? Subtitles);
}
