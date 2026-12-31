---
title: "Getting Started with Julython"
date: "2026-07-01"
slug: "getting-started"
blurb: "Sign in, hook up a repo, and start committing — your first Julython, step by step."
---

## What Is Julython?

Julython is a month-long coding event that has been running since 2012. It was loosely inspired by the now-defunct National Novel Writing Month, which encouraged participants to write 50,000 words to "win". We kept the spirit — pick a project, show up every day, and ship — but swapped the word count for commits and project health.

There is no prize, no leaderboard pressure, and no judging. Julython exists to give you a gentle, public reason to keep committing all month long. If you also code in the off months, there's J(an)ulython, which runs January 1–31 for the same points.

## Step 1: Sign In

Head to [julython.org](/) and sign in with GitHub. That's it — no separate account, no password to forget. We use your GitHub identity to build your profile and leaderboard entry.

## Step 2: Check Your GitHub Email

We don't verify email addresses ourselves — we just trust what GitHub says is verified. When you sign in, we pull the **verified** email addresses from your GitHub account, so it's worth making sure the email you commit with is one GitHub has verified ([github.com/settings/emails](https://github.com/settings/emails)). If you use GitHub's private noreply address, commit with that one. We will never display or share this information.

You can also set a display name in your [profile settings](/profile/settings) if you don't want to go by your GitHub name.

## Step 3: Hook Up a Repository

Go to your [webhooks page](/profile/webhooks), find the repository you want to track, and click the **Add Webhook** button — we'll take care of the rest.

Prefer to do it manually? Add a webhook to your repo on GitHub with these settings:

- **Payload URL**: `https://julython.org/api/v1/github`
- **Content type**: `application/json`
- **Events**: Just the push event

## Step 4: Commit All Month

Push to your repository's main (or default) branch and we'll pick it up automatically. For **public** repositories, the server scans your code from GitHub and scores it against eight health metrics. For **private** repositories, no server-side analysis runs — you still get credit for your commits, but not for the analysis metrics. This is deliberate: we care about [your privacy](/privacy) and will never hand your code to "Big Tech" for optional features.

## How Points Work (Short Version)

Every push event on your default branch triggers a scan that evaluates eight metrics: README, tests, CI, structure, linting, dependencies, docs, and AI-readiness. Each metric is scored 0–10 based on simple heuristics — no AI, no LLM, no guesses — and confirmed quality markers multiply that score.

You can link up to three repositories per game. The full breakdown of levels, multipliers, and how points are calculated is in our [scoring guide](/blog/scoring-2026).

## A Few Git Tips

Make sure your commits are associated with your GitHub account by checking your git email:

```bash
git config --global user.email
```

If it's wrong, set it:

```bash
git config --global user.email "me@example.com"
```

Already committed with the wrong email? Fix the most recent commit with:

```bash
git commit --amend --author="Me <me@example.com>"
```

## You've Got This

Start small. Clone an old project, pick up a tutorial repo, or scratch that itch for the tool you've been meaning to build. The only rule is that Julython is for Fun. See you on the leaderboard.