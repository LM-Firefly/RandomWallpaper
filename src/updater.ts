// Check GitHub releases for a newer version of the app.
//
// CI publishes a rolling release tagged `prerelease` (not a version tag), so the version is read from the installer asset names when the tag itself has none.
//  The REST API is tried first (it also reports the prerelease flag), but unauthenticated API calls are rate-limited per IP (60/h) and shared egress IPs exhaust that quickly
//  — so on any API failure we fall back to github.com's releases Atom feed + expanded-assets page, which are not subject to the API rate limit.

import { getVersion } from '@tauri-apps/api/app';
import { Bowl } from './bowl.js';

const REPO = 'LM-Firefly/RandomWallpaper';
const API_URL = `https://api.github.com/repos/${REPO}/releases?per_page=10`;
const RELEASES_PAGE = `https://github.com/${REPO}/releases`;
const ATOM_URL = `${RELEASES_PAGE}.atom`;

interface GitHubRelease {
    tag_name?: string;
    name?: string;
    html_url?: string;
    prerelease?: boolean;
    draft?: boolean;
    published_at?: string | null;
    assets?: Array<{ name?: string }>;
}

interface ParsedRelease {
    tag: string;
    url: string;
    prerelease: boolean;
    version: string;
}

export interface UpdateCheckResult {
    upToDate: boolean;
    currentVersion: string;
    /** '' when no version number could be parsed from the release. */
    latestVersion: string;
    releaseUrl: string;
    prerelease: boolean;
}

export async function checkForUpdate(): Promise<UpdateCheckResult> {
    const currentVersion = await getVersion();
    const bowl = new Bowl();
    let release: ParsedRelease | null = null;
    try {
        release = await fetchViaApi(bowl);
    } catch {
        release = null;
    }
    if (!release) release = await fetchViaAtom(bowl);
    return {
        upToDate: !release.version || !isNewerVersion(release.version, currentVersion),
        currentVersion,
        latestVersion: release.version,
        releaseUrl: release.url,
        prerelease: release.prerelease,
    };
}

async function fetchViaApi(bowl: Bowl): Promise<ParsedRelease> {
    const releases = await bowl.sendAndReceiveJson<GitHubRelease[]>(
        bowl.newGetMessage(API_URL, {
            'Accept': 'application/vnd.github+json',
            'X-GitHub-Api-Version': '2022-11-28',
        }),
    );
    // Newest non-draft release first; prereleases are included.
    const release = (Array.isArray(releases) ? releases : [])
        .filter((r) => r && !r.draft)
        .sort(
            (a, b) =>
                Date.parse(b.published_at ?? '') - Date.parse(a.published_at ?? ''),
        )[0];
    if (!release) throw new Error('No GitHub releases published yet');
    return {
        tag: String(release.tag_name ?? ''),
        url:
            String(release.html_url ?? '').trim() || RELEASES_PAGE,
        prerelease: Boolean(release.prerelease),
        version: releaseVersion(release),
    };
}

/** Fallback that avoids the REST API rate limit. */
async function fetchViaAtom(bowl: Bowl): Promise<ParsedRelease> {
    const xml = await bowl.sendAndReceiveText(bowl.newGetMessage(ATOM_URL));
    const doc = new DOMParser().parseFromString(xml, 'application/xml');
    const entry = doc.getElementsByTagName('entry')[0];
    if (!entry) throw new Error('No GitHub releases published yet');
    let href = '';
    for (const link of Array.from(entry.getElementsByTagName('link'))) {
        if (link.getAttribute('rel') === 'alternate') {
            href = link.getAttribute('href') ?? '';
            break;
        }
    }
    // The Atom <title> is the release *name*; the tag lives in the link.
    const tag = href.match(/\/releases\/tag\/([^/?#]+)/)?.[1] ?? '';
    const title = entry.getElementsByTagName('title')[0]?.textContent ?? '';
    let version = extractVersion(tag) ?? extractVersion(title);
    if (!version && tag) version = await versionFromAssetsPage(bowl, tag);
    return { tag, url: href || RELEASES_PAGE, prerelease: false, version: version ?? '' };
}

/** Asset filenames embed the version (e.g. RandomWallpaper_0.2.0_x64-setup.exe). */
async function versionFromAssetsPage(bowl: Bowl, tag: string): Promise<string | null> {
    try {
        const html = await bowl.sendAndReceiveText(
            bowl.newGetMessage(`${RELEASES_PAGE}/expanded_assets/${encodeURIComponent(tag)}`),
        );
        for (const m of html.matchAll(/[A-Za-z0-9._-]+\.(?:zip|exe|msi)/g)) {
            const v = extractVersion(m[0]);
            if (v) return v;
        }
    } catch {
        // asset page unavailable — leave version unknown
    }
    return null;
}

/** Version number from the tag, else from an installer asset name, else the title. */
function releaseVersion(release: GitHubRelease): string {
    const candidates = [
        release.tag_name ?? '',
        ...(release.assets ?? []).map((a) => a.name ?? ''),
        release.name ?? '',
    ];
    for (const c of candidates) {
        const v = extractVersion(c);
        if (v) return v;
    }
    return '';
}

/** First semver-ish "1.2.3" inside a tag / asset / release name. */
function extractVersion(s: string): string | null {
    return s.match(/\d+\.\d+\.\d+(?:[-+][0-9A-Za-z.-]+)?/)?.[0] ?? null;
}

/** Numeric dotted comparison: "1.2.3" vs "v1.2.3" or "1.2.3-beta" style tags. */
function isNewerVersion(latest: string, current: string): boolean {
    const a = parseVersion(latest);
    const b = parseVersion(current);
    for (let i = 0; i < Math.max(a.length, b.length); i++) {
        const d = (a[i] ?? 0) - (b[i] ?? 0);
        if (d !== 0) return d > 0;
    }
    return false;
}

function parseVersion(v: string): number[] {
    return v
        .trim()
        .replace(/^v/i, '')
        .split(/[.\-+_]/)
        .map((p) => parseInt(p, 10) || 0);
}
