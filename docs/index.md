---
layout: home
description: Go, reimagined.

hero:
  text: Go, reimagined.
  tagline: "GPP extends Go with classes, generics, exceptions, and more. <br>Build, run, and test existing Go projects unchanged."
  actions:
    - theme: brand
      text: Take a quick tour
      link: "#language-tour"
    - theme: alt
      text: Get started
      link: /guide/installation
---

<script setup>
import { onMounted, onUnmounted, ref } from 'vue'
import FeatureCatalog from './.vitepress/theme/FeatureCatalog.vue'

const latestChanges = [
  {
    date: '2026-12-03',
    title: 'Built-in account management',
    description: 'Add account management to your app with signup, sign-in, email verification, password recovery, sessions, and two-factor authentication by email code or authenticator app.',
    link: '/library/exp-http#accounts',
  },
  {
    date: '2026-11-05',
    title: 'Typed database queries',
    description: 'Use gpp/sql for typed scalar and struct queries, and gpp/orm for model-based persistence.',
    link: '/guide/sql',
  },
]
const activeLatestChange = ref(0)
const pointerInsideLatestChange = ref(false)
let latestChangeTimer

onMounted(() => {
  latestChangeTimer = window.setInterval(() => {
    if (!pointerInsideLatestChange.value) {
      activeLatestChange.value = (activeLatestChange.value + 1) % latestChanges.length
    }
  }, 6000)
})

onUnmounted(() => window.clearInterval(latestChangeTimer))
</script>

<footer
class="catalog-footer latest-change-card"
aria-roledescription="carousel"
aria-label="Recent updates"
@mouseenter="pointerInsideLatestChange = true"
@mouseleave="pointerInsideLatestChange = false"
>
<div class="catalog-footer-copy" role="group" aria-roledescription="slide" :aria-label="`Update ${activeLatestChange + 1} of ${latestChanges.length}`" aria-live="off">
<p class="catalog-footer-eyebrow"><span class="latest-change-ribbon">What's new</span> {{ latestChanges[activeLatestChange].date }}</p>
<h2>{{ latestChanges[activeLatestChange].title }}</h2>
<p>{{ latestChanges[activeLatestChange].description }}</p>
</div>
<div class="latest-change-actions">
<a :href="latestChanges[activeLatestChange].link">Learn more <span aria-hidden="true">→</span></a>
<a class="latest-change-changelog" href="https://github.com/telgatech/gpp/blob/main/CHANGELOG.md">See changelog</a>
</div>
<div class="latest-change-controls" role="group" aria-label="Choose an update">
<button
v-for="(change, index) in latestChanges"
:key="change.title"
type="button"
:aria-label="`Show ${change.title}`"
:aria-pressed="activeLatestChange === index"
@click="activeLatestChange = index"
></button>
</div>
</footer>

<FeatureCatalog />

<div class="home-faq-heading">
<h2 class="home-faq-title">Frequently asked questions</h2>
<p>Quick answers about GPP, its current status, and how to get involved.</p>
</div>

<div class="home-faq">

<details>
<summary>What is GPP?</summary>
<p>GPP is an experiment in adding higher-level language features to Go while preserving Go’s familiar tools, packages, and runtime. It adds classes, class composition, generics, overloaded functions, named arguments, exceptions, extension methods, and more.</p>
</details>

<details>
<summary>What does GPP stand for?</summary>
<p>GPP is a playful nod to Go++ echoing how C++ grew from C.</p>
</details>

<details>
<summary>Is GPP an official Go project?</summary>
<p>No. GPP is an independent project and is not affiliated with or endorsed by Google or the Go team.</p>
</details>

<details>
<summary>How does GPP work with Go?</summary>
<p>GPP lowers to ordinary Go, so projects can use existing Go packages and interoperate with Go code. Compile <code>.gpp</code> files with the <code>gpp</code> CLI; the Go toolchain then builds and runs the generated Go. <a href="/guide/installation">Install GPP</a> or browse the <a href="/examples/">complete examples</a>.</p>
</details>

<details>
<summary>Can GPP be a drop-in replacement for an existing Go project?</summary>
<p>Yes, you can use <code>gpp build</code>, <code>gpp run</code>, and <code>gpp test</code> with Go-only targets and standard Go flags; GPP passes them through to the Go toolchain without requiring source changes. The <a href="/examples/interop-go-project">Go-only reference project</a> checks this on an unchanged multi-package Go project. Add <code>.gpp</code> files whenever you want to use GPP features. See the <a href="/guide/project-cli">project CLI guide</a>.</p>
</details>

<details>
<summary>Can I adopt GPP gradually?</summary>
<p>Yes. Start with familiar Go syntax and compile <code>.go</code> files with <code>gpp run</code>. Add GPP features like classes or named arguments when they help, and keep existing Go code alongside it. See <a href="/guide/interop">how Go and GPP work together</a>.</p>
</details>

<details>
<summary>How does GPP implement class inheritance?</summary>
<p>GPP implements class inheritance through Go-style composition: each parent becomes an embedded field in the generated struct and keeps its own state. A child inherits accessible members, can override methods, and can be used through each parent class type. If multiple parent paths expose the same name, unqualified access is a compile-time error; qualify the parent path to choose a member.</p>
</details>

<details>
<summary>Is GPP ready for production?</summary>
<p>GPP is still an experiment and has not yet received broad community review. Until then, please don’t adopt it casually for production systems.</p>
</details>


<details>
<summary>How do I report bugs?</summary>
<p>Please report bugs through <a href="https://github.com/telgatech/gpp/issues">GitHub Issues</a> with your current GPP version, the last version that worked, a small reproducer, and the full error output.</p>
</details>

<details>
<summary>What license applies to GPP?</summary>
<p>GPP uses the same BSD 3-Clause license as Go. You can use, modify, and redistribute GPP in source or binary form, including commercially, as long as you follow the license conditions. See the <a href="https://github.com/telgatech/gpp/blob/main/LICENSE">full license</a>. Some bundled third-party components have their own notices and licenses.</p>
</details>

<details>
<summary>Can I contribute?</summary>
<p>Pull requests are welcome. Please read the <a href="/contribution">contribution guidelines</a> before opening one. For larger feature ideas, start a Discussion first so we can explore the design together. You can also share questions, ideas, and bug reports through <a href="https://github.com/telgatech/gpp/issues">GitHub Issues</a> or <a href="https://github.com/telgatech/gpp/discussions">GitHub Discussions</a>.</p>
</details>

<details>
<summary>Are AI-assisted contributions welcome?</summary>
<p>This codebase already includes work made with large language models. If you use AI to develop an idea or report, share it through Issues or Discussions. Any proposed changes should advance the compiler or developer productivity without reducing quality or performance.</p>
</details>

<details>
<summary>How can I try GPP?</summary>
<p>Follow the <a href="/guide/installation">installation guide</a> to install GPP and create your first project.</p>
</details>

</div>

<footer class="catalog-footer">
<div class="catalog-footer-copy">
<p class="catalog-footer-eyebrow">Ready to try GPP?</p>
<h2>Build your first project</h2>
<p>Installing GPP is easy, and if you know Go, we think you’ll pick up the essentials in an afternoon!</p>
</div>
<a href="/guide/installation">Get started <span aria-hidden="true">→</span></a>
</footer>
