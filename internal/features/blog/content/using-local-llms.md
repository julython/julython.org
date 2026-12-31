---
title: "Using local LLMs for development"
date: "2026-12-08"
slug: "using-local-llms"
blurb: "How to stick it to the man while actually using that expensive machine you bought!"
---

## Why Local Inference?

The tools have never been easier to use and you can get some pretty good results if you have a bit of patience. The models keep improving, especially the MoE models that are fast, as they only activate 3-4B params out of the 35B they start with. 

Imagine using AI without your wifi on. "That's shocking," I know, right! It makes me feel better about the tech when I control it and see exactly how it is working. It is slow, but even as I write this that is changing for the better. The local model scene has come a long way; depending on your specs, it might soon match frontier models. I find it is best to run it in the background so that you aren't waiting constantly on feedback. We can do this with a simple agent setup. 

> Save money, support local artists, keep your fruit of the month club membership private, and don't feed the billionaire boys club.

First, you need to be careful about security. These models are from random folks on the internet, so don't just give them the keys to your castle. Always run the 'agent/harness' in a sandbox and/or create different accounts or API keys specifically for the LLMs to use. The key is to limit the blast radius of the things it could do if it 'goes wild'.

## Get a Mac

Seriously, they are expensive, but they are worth it. The main positive for them is that they have a unified memory for both the CPU and the GPU, which means if you get one with more RAM (24GB to 32GB, minus about 4GB for the OS) you have about 20GB to 28GB left over for your code and the LLM. That makes it possible to run slightly larger models, but they do run a bit slow. Small parameter models run faster, but the trade-off is that you get less accurate results or just lower quality in general, especially for code.

I admit I was lucky when I purchased my mac mini, the specs are great and the price was reasonable. If you happen to get your hands on some good hardware, great! Otherwise, you can still follow along; it is always good to know how things work, and all the security setup is good for those cheap (for now) frontier models. 

## Install `omlx`

Trust me, don't try anything else — just head over to https://omlx.ai and get it today. 

Or you can use brew, which is what I do.

```bash
brew install omlx
```

You'll need to download some models or just kick the tires a bit. The `Chat` interface is a pretty nice feature. You can use it just like your girlfriend Claude, except this is all localStorage in your browser, so it's private to you — and to hackers with mad JS skillz. Visit:

[http://127.0.0.1:8000/admin/dashboard](http://127.0.0.1:8000/admin/dashboard)

> **NOTE:**
> You'll need to pick a port to expose and set a password when you set up `omlx`, then use that port and password to connect.

It is pretty straightforward, so I won't explain it. Pick your favorite model that is named `Qwen4-35B-A3B` (beware of the 'trust remote code' bs — don't use one of those). Yes, there are others, but this one is the best.

`omlx` is running on your machine directly, but you'll be interacting only with the API.

## Add `Splash` for speed

`omlx` is a fine server, but it is not the fastest thing you can run on a Mac, and it cannot run GGUF models on its own. For raw tokens per second, install [Splash](https://github.com/incoai/splash), Inco AI's inference engine built for Apple silicon, and serve a model:

```bash
brew install incoai/tap/splash
splash serve --model unsloth/Qwen4-35B-A3B-GGUF:UD-Q4_K_M
```

The moment Splash is serving the GGUF, `omlx` picks it up and configures it correctly for you. Splash does the running, `omlx` does the picking-up, and that is the whole trick.

```mermaid
graph LR
    Code[Your code or agent] --> OMLX[omlx server]
    OMLX --> Splash[Splash engine]
    Splash --> GPU[Metal GPU on your Mac]
```

> **NOTE:**
> Two catches. Splash needs an M3 or newer Mac on macOS 26 or later, and it runs a specific set of models rather than the open zoo. Qwen4-35B-A3B, Qwen3.8-Flash-Next, Muse-Glimmer-1.5-30B, Mistral-5-Nano, and Inkling-2-Mini lead the list. The [models page](https://github.com/incoai/splash#models) is the source of truth for what's current. M1/M2 owners have community ports with rewritten Metal kernels, but your mileage may vary.

## Where this leads: `openspec-agent`

So you have a fast local LLM. What do you do with it? I built [openspec-agent](https://github.com/rmyers/openspec-agent). It watches a repo for issues labeled `agent` and runs the OpenSpec workflow on them: propose a change, apply it as a draft PR, then archive the spec. But the workflow is the boring part. The point is how it is built so it cannot ruin your life.

Using Docker Compose, we can run multiple containers and limit the networking and secret access. One container runs the `agent` that interacts with the LLM. The other container is the `proxy`, which has access to the secrets and injects them into the headers of the requests. Since the LLM in the `agent` container cannot read the secrets directly, it can only use the predetermined endpoints that are specifically set up in the `proxy`. Your use case will be different for sure, but it should be easy to have your LLM add an endpoint for the `agent` to read your email. 

But if you are here, you probably want this doohickey to write code for you in a secure way. For instance, you'll want this `agent` to be a different identity on GitHub and to sign all the commits it makes. The `proxy` serves an ssh-agent-protocol socket so the `agent` doesn't even know it is not running locally.

```mermaid
graph LR
    Agent[agent container - no secrets] -->|signing request| Proxy[proxy container - holds tokens and key]
    Proxy --> GitHub[Draft PR on GitHub]
```

### Getting it running

Docker Compose brings up three containers: the `agent`, the `proxy`, and a read-only `dashboard`. Install the toolchain (Docker Desktop, plus `node`, `git`, and `gh`), then clone and configure:

```bash
git clone https://github.com/rmyers/openspec-agent.git
cd openspec-agent
cp .env.example .env
```

Fill in `.env` with your repo, the maintainers allowed to trigger it, your GitHub token, and the model endpoint. This is the step this post is really about. Point the endpoint at your own machine instead of Anthropic:

```env
GITHUB_OWNER=your-org
GITHUB_REPO=your-repo
MAINTAINERS=your-github-username
GITHUB_TOKEN=your-github-token
LLM_API_URL=http://127.0.0.1:8000
LLM_API_KEY=your-omlx-api-password
MODEL_NAME=your-local-model
```

`omlx` and Splash both serve an OpenAI-compatible API on port 8000, so that URL is just your own machine. `omlx` also makes you set a password for that API. Whatever you pick is what goes in `LLM_API_KEY`, so the proxy can present it when it injects credentials into requests.

Every commit the agent writes is SSH-signed, and the private key never touches the agent container. Generate one and register the public half as a **signing key** on GitHub:

```bash
mkdir -p secrets
ssh-keygen -t ed25519 -f secrets/git_signing_key -N ''
chmod 400 secrets/git_signing_key
```

On the GitHub side, you need a fine-grained token (Contents, Issues, and Pull requests set to read/write), an `agent` label on the repo, and **require review after changes** enabled in branch protection.

Then start it and watch it work:

```bash
docker compose up -d
docker compose logs -f agent
```

Label an issue `agent` and it proposes a change, opens a draft PR with per-task commits, and archives the spec once you re-approve and merge. The dashboard on `localhost:3001` shows the live state.

That is the short version. The repo's [getting started guide](https://github.com/rmyers/openspec-agent/blob/main/docs/getting-started.md) covers the GitHub App option for production and troubleshooting.

When you are done, just stop it (and optionally remove the volumes):

```bash
docker compose down

# to clear the volumes 
# docker compose down -v 
```

## Next Up

For this year's J(an)ulython I plan on making some improvements and getting it to work with a GitHub App. Since Julython is built on webhooks, I'm thinking of ways to incorporate this into a tool you can run locally that triggers on these webhooks as well. Stay tuned for more. [Get Started](/blog/getting-started) if you haven't already! 
