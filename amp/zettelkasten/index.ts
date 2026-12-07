import type { PluginAPI, PluginEventContext } from "@ampcode/plugin"
import { execFile } from "node:child_process"
import { createHash } from "node:crypto"
import { access, chmod, mkdir, readFile, rename, rm, writeFile } from "node:fs/promises"
import { homedir } from "node:os"
import path from "node:path"

const VERSION = "0.7.0"

export const description =
	"In an Amp orb, installs zettel and clones and pushes the zettelkasten archive when a thread starts. Does nothing outside orbs."

const RELEASES = "chrisfls/agent-zettelkasten"

// Defaults for the agent's shell. A value already in the environment, such as
// one from Amp settings that arrives through ~/.env, wins.
const DEFAULTS = `: "\${ZETTEL_HOME:=$HOME/zettelkasten}"
: "\${ZETTEL_REMOTE_URL:=https://github.com/chrisfls/timeline-zettelkasten.git}"
: "\${ZETTEL_REQUIRE_PUSH:=1}"
: "\${ZETTEL_SUMMARIZER:=amp -x -m low}"
export ZETTEL_HOME ZETTEL_REMOTE_URL ZETTEL_REQUIRE_PUSH ZETTEL_SUMMARIZER`

type Ctx = PluginEventContext<"session.start">

export default function (amp: PluginAPI) {
	if (process.env.AMP_ORB !== "1") return

	const binDir = path.join(amp.system.cacheDirectory, VERSION)
	const binary = path.join(binDir, "zettel")
	let installing: Promise<void> | undefined

	amp.on("session.start", async (_event, ctx) => {
		try {
			installing ??= install(binDir, binary).finally(() => (installing = undefined))
			await installing
			await prepareArchive(ctx, await writeWrapper(binary))
		} catch (err) {
			await report(ctx, err instanceof Error ? err.message : String(err))
		}
	})
}

// sh runs a script with bash in the plugin's environment, which Amp's executor
// also gives the agent's shell. A login shell would reset PATH from
// /etc/profile and lose ~/.amp/bin, where the orb's gh lives. The plugin never
// reads ~/.env.
function sh(script: string, ...args: string[]): Promise<{ code: number; out: string; err: string }> {
	return new Promise((resolve) => {
		execFile("bash", ["-c", script, "zettelkasten", ...args], { timeout: 300_000, maxBuffer: 16 << 20 }, (error, out, err) => {
			const code = error ? (typeof error.code === "number" ? error.code : 1) : 0
			resolve({ code, out: String(out), err: String(err) })
		})
	})
}

async function install(binDir: string, binary: string) {
	if (await exists(binary)) return
	const os = { linux: "linux", darwin: "darwin" }[process.platform as string]
	const arch = { arm64: "arm64", x64: "amd64" }[process.arch as string]
	if (!os || !arch) throw new Error(`no zettel release for ${process.platform}/${process.arch}`)
	const name = `zettel_${VERSION}_${os}_${arch}`
	const tmp = `${binDir}.tmp-${process.pid}`
	await rm(tmp, { recursive: true, force: true })
	await mkdir(tmp, { recursive: true })
	try {
		const dl = await sh(
			'gh release download "v$1" -R "$2" -D "$3" -p "$4.tar.gz" -p checksums.txt',
			VERSION,
			RELEASES,
			tmp,
			name,
		)
		if (dl.code !== 0) throw new Error(`cannot download zettel v${VERSION}: ${dl.err || dl.out}`)
		const sums = await readFile(path.join(tmp, "checksums.txt"), "utf8")
		const want = sums.match(new RegExp(`^([0-9a-f]{64}) [ *]?${name.replaceAll(".", "\\.")}\\.tar\\.gz$`, "m"))?.[1]
		const got = createHash("sha256").update(await readFile(path.join(tmp, `${name}.tar.gz`))).digest("hex")
		if (want !== got) throw new Error(`zettel v${VERSION} does not match checksums.txt; installed nothing`)
		const x = await sh('tar -xzf "$1/$2.tar.gz" -C "$1"', tmp, name)
		if (x.code !== 0) throw new Error(`cannot extract zettel v${VERSION}: ${x.err}`)
		await mkdir(binDir, { recursive: true })
		await chmod(path.join(tmp, name, "zettel"), 0o755)
		await rename(path.join(tmp, name, "zettel"), binary)
	} finally {
		await rm(tmp, { recursive: true, force: true })
	}
}

// ~/.local/bin is on the agent shell's PATH in Amp's orb image, ahead of the
// system directories, and holds nothing else of Amp's.
async function writeWrapper(binary: string) {
	const dir = path.join(homedir(), ".local", "bin")
	const quoted = `'${binary.replaceAll("'", `'\\''`)}'`
	const script = `#!/bin/sh\n# Written by the zettelkasten Amp plugin v${VERSION}.\n${DEFAULTS}\nexec ${quoted} "$@"\n`
	await mkdir(dir, { recursive: true })
	const tmp = path.join(dir, `.zettel.tmp-${process.pid}`)
	await writeFile(tmp, script, { mode: 0o755 })
	const wrapper = path.join(dir, "zettel")
	await rename(tmp, wrapper)
	return wrapper
}

async function prepareArchive(ctx: Ctx, zettel: string) {
	const where = await sh('"$1" where', zettel)
	if (where.code !== 0) throw new Error(`zettel where failed: ${where.err || where.out}`)

	const remote = await sh(`${DEFAULTS}\nprintf '%s\\n' "$ZETTEL_REMOTE_URL"; git -C "$ZETTEL_HOME" remote get-url origin`)
	const [want, origin] = remote.out.split("\n")
	if (!origin) {
		const add = await sh(`${DEFAULTS}\ngit -C "$ZETTEL_HOME" remote add origin "$ZETTEL_REMOTE_URL"`)
		if (add.code !== 0) throw new Error(`cannot add origin: ${add.err}`)
	} else if (repo(origin) !== repo(want)) {
		throw new Error(`the archive's origin is ${origin}, not ${want}; changed nothing`)
	}

	const sync = await sh('"$1" sync', zettel)
	if (sync.code !== 0) throw new Error(`zettel sync failed: ${sync.err || sync.out}`)
	ctx.logger.log(redact(`archive ready: ${sync.out}`))
}

// repo reduces a Git URL to host/owner/name for comparison.
function repo(url: string) {
	return redact(url)
		.trim()
		.toLowerCase()
		.replace(/^[a-z+]+:\/\//, "")
		.replace(/^git@([^:]+):/, "$1/")
		.replace(/\/+$/, "")
		.replace(/\.git$/, "")
}

async function report(ctx: Ctx, message: string) {
	const text = redact(`zettelkasten: ${message}`)
	ctx.logger.log(text)
	await ctx.ui.notify(text)
}

// redact drops lines that name ~/.env and strips credentials from URLs and
// GitHub tokens from the rest.
function redact(text: string) {
	return text
		.split("\n")
		.filter((line) => !line.includes(".env"))
		.map((line) =>
			line
				.replace(/([a-z+]+:\/\/)[^/\s@]+@/gi, "$1")
				.replace(/\b(gh[opsur]_|github_pat_)[A-Za-z0-9_]+/g, "$1[redacted]"),
		)
		.join("\n")
		.trim()
}

async function exists(file: string) {
	try {
		await access(file)
		return true
	} catch {
		return false
	}
}
