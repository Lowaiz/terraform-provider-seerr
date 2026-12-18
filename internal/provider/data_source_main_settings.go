package provider

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &MainSettingsDataSource{}

type MainSettingsDataSource struct {
	client *APIClient
}

type MainSettingsDataSourceModel struct {
	AppTitle              types.String                    `tfsdk:"app_title"`
	ApplicationURL        types.String                    `tfsdk:"application_url"`
	MediaServerType       types.String                    `tfsdk:"media_server_type"`
	TrustProxy            types.Bool                      `tfsdk:"trust_proxy"`
	CSRFProtection        types.Bool                      `tfsdk:"csrf_protection"`
	ImageProxy            types.Bool                      `tfsdk:"image_proxy"`
	CacheImages           types.Bool                      `tfsdk:"cache_images"`
	Locale                types.String                    `tfsdk:"locale"`
	DiscoverRegion        types.String                    `tfsdk:"discover_region"`
	StreamingRegion       types.String                    `tfsdk:"streaming_region"`
	Region                types.String                    `tfsdk:"region"`
	OriginalLanguage      types.String                    `tfsdk:"original_language"`
	BlocklistRegion       types.String                    `tfsdk:"blocklist_region"`
	BlocklistLanguage     types.String                    `tfsdk:"blocklist_language"`
	BlocklistedTags       types.String                    `tfsdk:"blocklisted_tags"`
	BlocklistedTagsLimit  types.Int64                     `tfsdk:"blocklisted_tags_limit"`
	HideAvailable         types.Bool                      `tfsdk:"hide_available"`
	HideBlocklisted       types.Bool                      `tfsdk:"hide_blocklisted"`
	HideRequested         types.Bool                      `tfsdk:"hide_requested"`
	PartialRequests       types.Bool                      `tfsdk:"partial_requests"`
	EnableSpecialEpisodes types.Bool                      `tfsdk:"enable_special_episodes"`
	LocalLogin            types.Bool                      `tfsdk:"local_login"`
	MediaServerLogin      types.Bool                      `tfsdk:"media_server_login"`
	NewPlexLogin          types.Bool                      `tfsdk:"new_plex_login"`
	DefaultQuotas         *MainSettingsDefaultQuotasModel `tfsdk:"default_quotas"`
	DefaultPermissions    types.Int64                     `tfsdk:"default_permissions"`
	YoutubeURL            types.String                    `tfsdk:"youtube_url"`
	VersionCheck          types.Bool                      `tfsdk:"version_check"`
	PlexLogin             types.Bool                      `tfsdk:"plex_login"`
	MovieRequestsEnabled  types.Bool                      `tfsdk:"movie_requests_enabled"`
	SeriesRequestsEnabled types.Bool                      `tfsdk:"series_requests_enabled"`
	EnableReportAnIssue   types.Bool                      `tfsdk:"enable_report_an_issue"`
	MovieRequestLimit     types.Int64                     `tfsdk:"movie_request_limit"`
	SeriesRequestLimit    types.Int64                     `tfsdk:"series_request_limit"`
	ResponseJSON          types.String                    `tfsdk:"response_json"`
	StatusCode            types.Int64                     `tfsdk:"status_code"`
}

func mainSettingsQuotaDataSourceBlock(media string) schema.SingleNestedBlock {
	return schema.SingleNestedBlock{
		MarkdownDescription: "Default " + media + " request quota.",
		Attributes: map[string]schema.Attribute{
			"limit": schema.Int64Attribute{
				MarkdownDescription: "Maximum " + media + " requests per quota window (`0` is unlimited).",
				Computed:            true,
			},
			"days": schema.Int64Attribute{
				MarkdownDescription: "Quota window length in days (`0` is unlimited).",
				Computed:            true,
			},
		},
	}
}

func mainSettingsDefaultQuotasDataSourceBlock() schema.SingleNestedBlock {
	return schema.SingleNestedBlock{
		MarkdownDescription: "Default request quotas applied to new users. Matches the Seerr `defaultQuotas` setting.",
		Blocks: map[string]schema.Block{
			"movie": mainSettingsQuotaDataSourceBlock("movie"),
			"tv":    mainSettingsQuotaDataSourceBlock("series"),
		},
	}
}

func NewMainSettingsDataSource() datasource.DataSource { return &MainSettingsDataSource{} }

func (d *MainSettingsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_main_settings"
}

func (d *MainSettingsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Read Seerr main settings via /api/v1/settings/main.",
		Attributes: map[string]schema.Attribute{
			"app_title": schema.StringAttribute{
				MarkdownDescription: "The application title.",
				Computed:            true,
			},
			"application_url": schema.StringAttribute{
				MarkdownDescription: "The application URL.",
				Computed:            true,
			},
			"media_server_type": schema.StringAttribute{
				MarkdownDescription: "The media server type (`plex`, `jellyfin`, or `emby`). Emby connection settings use the Jellyfin hostname and API key after `media_server_type = \"emby\"`.",
				Computed:            true,
			},
			"trust_proxy": schema.BoolAttribute{
				MarkdownDescription: "Whether to trust the proxy.",
				Computed:            true,
				DeprecationMessage:  "`trust_proxy` moved to `seerr_network_settings` in Seerr v3.",
			},
			"csrf_protection": schema.BoolAttribute{
				MarkdownDescription: "Whether CSRF protection is enabled.",
				Computed:            true,
				DeprecationMessage:  "`csrf_protection` moved to `seerr_network_settings` in Seerr v3.",
			},
			"image_proxy": schema.BoolAttribute{
				MarkdownDescription: "Whether the image proxy is enabled.",
				Computed:            true,
				DeprecationMessage:  "Use `cache_images`; Seerr v3 exposes this setting as `cacheImages`.",
			},
			"cache_images": schema.BoolAttribute{
				MarkdownDescription: "Whether Seerr caches proxied images.",
				Computed:            true,
			},
			"locale": schema.StringAttribute{
				MarkdownDescription: "The application locale.",
				Computed:            true,
			},
			"discover_region": schema.StringAttribute{
				MarkdownDescription: "The Discover region used by Seerr.",
				Computed:            true,
			},
			"streaming_region": schema.StringAttribute{
				MarkdownDescription: "The streaming region used by Seerr.",
				Computed:            true,
			},
			"region": schema.StringAttribute{
				MarkdownDescription: "The application region.",
				Computed:            true,
				DeprecationMessage:  "Use `streaming_region` and `discover_region`; Seerr v3 split the legacy region field.",
			},
			"original_language": schema.StringAttribute{
				MarkdownDescription: "The original language.",
				Computed:            true,
			},
			"blocklist_region": schema.StringAttribute{
				MarkdownDescription: "Region used to filter blocklisted content. Matches the Seerr `blocklistRegion` setting.",
				Computed:            true,
			},
			"blocklist_language": schema.StringAttribute{
				MarkdownDescription: "Language used to filter blocklisted content. Matches the Seerr `blocklistLanguage` setting.",
				Computed:            true,
			},
			"blocklisted_tags": schema.StringAttribute{
				MarkdownDescription: "Comma-separated TMDB keyword IDs to blocklist. Matches the Seerr `blocklistedTags` setting.",
				Computed:            true,
			},
			"blocklisted_tags_limit": schema.Int64Attribute{
				MarkdownDescription: "Maximum number of blocklisted tags. Matches the Seerr `blocklistedTagsLimit` setting.",
				Computed:            true,
			},
			"hide_available": schema.BoolAttribute{
				MarkdownDescription: "Whether to hide available media.",
				Computed:            true,
			},
			"hide_blocklisted": schema.BoolAttribute{
				MarkdownDescription: "Whether to hide blocklisted media. Matches the Seerr `hideBlocklisted` setting.",
				Computed:            true,
			},
			"hide_requested": schema.BoolAttribute{
				MarkdownDescription: "Whether to hide requested media.",
				Computed:            true,
			},
			"partial_requests": schema.BoolAttribute{
				MarkdownDescription: "Whether partial requests are allowed.",
				Computed:            true,
			},
			"enable_special_episodes": schema.BoolAttribute{
				MarkdownDescription: "Whether users can request special episodes (season 0). Matches the Seerr `enableSpecialEpisodes` setting.",
				Computed:            true,
			},
			"local_login": schema.BoolAttribute{
				MarkdownDescription: "Whether local login is enabled.",
				Computed:            true,
			},
			"media_server_login": schema.BoolAttribute{
				MarkdownDescription: "Whether media-server login is enabled.",
				Computed:            true,
			},
			"new_plex_login": schema.BoolAttribute{
				MarkdownDescription: "Whether the new Plex login is enabled.",
				Computed:            true,
			},
			"default_permissions": schema.Int64Attribute{
				MarkdownDescription: "Numeric permissions bitmask applied to new users. Combine flags with the `seerr_permission_set` data source. Matches the Seerr `defaultPermissions` setting.",
				Computed:            true,
			},
			"youtube_url": schema.StringAttribute{
				MarkdownDescription: "YouTube base URL used for trailer links. Matches the Seerr `youtubeUrl` setting.",
				Computed:            true,
			},
			"version_check": schema.BoolAttribute{
				MarkdownDescription: "Whether Seerr checks for newer application versions. Matches the Seerr `versionCheck` setting.",
				Computed:            true,
			},
			"plex_login": schema.BoolAttribute{
				MarkdownDescription: "Whether Plex login is enabled.",
				Computed:            true,
				DeprecationMessage:  "Use `media_server_login`; Seerr v3 generalized Plex login to media-server login.",
			},
			"movie_requests_enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether movie requests are enabled.",
				Computed:            true,
				DeprecationMessage:  "Seerr v3 removed this main setting; use `partial_requests` and user quota settings instead.",
			},
			"series_requests_enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether series requests are enabled.",
				Computed:            true,
				DeprecationMessage:  "Seerr v3 removed this main setting; use `partial_requests` and user quota settings instead.",
			},
			"enable_report_an_issue": schema.BoolAttribute{
				MarkdownDescription: "Whether the 'Report an Issue' feature is enabled.",
				Computed:            true,
				DeprecationMessage:  "Seerr v3 no longer exposes this value from `/api/v1/settings/main`.",
			},
			"movie_request_limit": schema.Int64Attribute{
				MarkdownDescription: "The movie request limit.",
				Computed:            true,
				DeprecationMessage:  "Seerr v3 moved request limits into user quota settings.",
			},
			"series_request_limit": schema.Int64Attribute{
				MarkdownDescription: "The series request limit.",
				Computed:            true,
				DeprecationMessage:  "Seerr v3 moved request limits into user quota settings.",
			},
			"response_json": schema.StringAttribute{
				MarkdownDescription: "Raw JSON response body.",
				Computed:            true,
			},
			"status_code": schema.Int64Attribute{
				MarkdownDescription: "HTTP status code.",
				Computed:            true,
			},
		},
		Blocks: map[string]schema.Block{
			"default_quotas": mainSettingsDefaultQuotasDataSourceBlock(),
		},
	}
}

func (d *MainSettingsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*APIClient)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Configure Type", fmt.Sprintf("Expected *APIClient, got %T", req.ProviderData))
		return
	}
	d.client = c
}

func (d *MainSettingsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data MainSettingsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	res, err := d.client.Request(ctx, "GET", "/api/v1/settings/main", "", nil)
	if err != nil {
		resp.Diagnostics.AddError("Read Failed", err.Error())
		return
	}
	if !StatusIsOK(res.StatusCode) {
		resp.Diagnostics.AddError("Read Failed", fmt.Sprintf("status %d: %s", res.StatusCode, string(res.Body)))
		return
	}

	var decoded map[string]any
	if err := json.Unmarshal(res.Body, &decoded); err != nil {
		resp.Diagnostics.AddError("Read Failed", fmt.Sprintf("failed to decode response: %s", err))
		return
	}

	data.StatusCode = types.Int64Value(int64(res.StatusCode))
	data.ResponseJSON = types.StringValue(string(res.Body))

	values := decodeMainSettings(decoded)
	data.AppTitle = values.AppTitle
	data.ApplicationURL = values.ApplicationURL
	data.MediaServerType = values.MediaServerType
	data.TrustProxy = values.TrustProxy
	data.CSRFProtection = values.CSRFProtection
	data.ImageProxy = values.ImageProxy
	data.CacheImages = values.CacheImages
	data.Locale = values.Locale
	data.DiscoverRegion = values.DiscoverRegion
	data.StreamingRegion = values.StreamingRegion
	data.Region = values.Region
	data.OriginalLanguage = values.OriginalLanguage
	data.HideAvailable = values.HideAvailable
	data.HideRequested = values.HideRequested
	data.PartialRequests = values.PartialRequests
	data.EnableSpecialEpisodes = values.EnableSpecialEpisodes
	data.LocalLogin = values.LocalLogin
	data.MediaServerLogin = values.MediaServerLogin
	data.NewPlexLogin = values.NewPlexLogin
	data.PlexLogin = values.PlexLogin
	data.DefaultPermissions = values.DefaultPermissions
	data.VersionCheck = values.VersionCheck
	data.MovieRequestsEnabled = values.MovieRequestsEnabled
	data.SeriesRequestsEnabled = values.SeriesRequestsEnabled
	data.EnableReportAnIssue = values.EnableReportAnIssue
	data.MovieRequestLimit = values.MovieRequestLimit
	data.SeriesRequestLimit = values.SeriesRequestLimit
	data.HideBlocklisted = values.HideBlocklisted
	data.YoutubeURL = values.YoutubeURL
	data.BlocklistRegion = values.BlocklistRegion
	data.BlocklistLanguage = values.BlocklistLanguage
	data.BlocklistedTags = values.BlocklistedTags
	data.BlocklistedTagsLimit = values.BlocklistedTagsLimit
	data.DefaultQuotas = values.DefaultQuotas

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
