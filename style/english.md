# English style for articles that sound like a person wrote them

A textbook for engineers, founders and AI agents who write technical blog posts, release announcements, essays and conference talks about Kubernetes, cloud platforms and open source research projects.

Version of 2026-12-03. Every rule here comes from a published source, listed at the end of each chapter and in the appendix. Where sources disagree, the chapter says so and picks a side.

How to use this book. A human reads chapters 1 to 9 once and keeps chapter 10 open while editing. An AI agent loads the whole file as a style reference, drafts, and then runs the procedure in chapter 10 line by line before handing the text over. Writers whose first language is Russian should also run the checks in chapter 11.

---

## Chapter 1. What makes prose sound human

A reader decides within two or three sentences whether a person is talking to them. The decision is not mysterious. Human prose has a speaker who knows something specific, wants the reader to understand one thing, and is willing to be wrong in public. Machine-sounding prose has none of these. It is grammatical, balanced and empty: every claim is hedged, every list has three items, every paragraph ends by restating why the paragraph mattered.

Steven Pinker calls the target "classic style": the writer has seen something in the world and points at it so the reader can see it too. Prose becomes "a window onto the world" ([Scientific American interview](https://www.scientificamerican.com/article/steven-pinker-s-sense-of-style/)). The writer and the reader are equals in conversation; the writer is not performing, defending, or covering every base. The opposite stance, which Pinker associates with academic and corporate writing, is self-conscious: the text talks about itself ("in this article we will explore"), about the field ("in today's rapidly evolving cloud landscape"), and about its own caution ("it is important to note that results may vary").

Large language models default to that second stance because it is the statistical centre of the text they were trained on, and because their tuning rewards answers that look thorough and offend no one. The result has a recognisable fingerprint. The Wikipedia community, which has had to clean up thousands of machine-written articles, keeps the most detailed public catalogue of it ([Wikipedia: Signs of AI writing](https://en.wikipedia.org/wiki/Wikipedia:Signs_of_AI_writing)). Its headings already read like a diagnosis: undue emphasis on significance and legacy, superficial analyses, vague attributions, outline-like conclusions about challenges and future prospects, negative parallelisms, the rule of three, avoidance of the plain verb "is".

Five properties separate human prose from that fingerprint. Each later chapter works on one of them.

1. **A specific speaker.** Someone with a name did something, saw something, and has an opinion about it. "We moved our etcd to local NVMe after the third leader election storm in a week" has a speaker. "Organizations increasingly recognise the importance of storage performance" does not.
2. **Specific content.** Nouns you can point at, numbers that mean something, commands you can run. Abstraction is allowed only after the concrete case has been shown.
3. **Uneven rhythm.** People write a long sentence that carries a chain of reasoning, then a short one that lands the point. Models write sentence after sentence of the same length and shape. (The 2026 update of the Wikipedia list notes a new tell: many short sentences of eight to twenty words separated by full stops.)
4. **Commitment.** The writer says what they think and accepts the risk. One limitation is stated once, as a fact. No ritual hedging.
5. **Selection.** A human leaves things out. A model includes the security section, the cost section, the future outlook and the summary because they are usually there. Paul Graham puts the test bluntly: "If you say nothing simply, it will be obvious to everyone, including you" ([Write Simply](https://paulgraham.com/simply.html)).

Kurt Vonnegut's first rule says the same from the other side: "Find a subject you care about." Caring, he argues, not games with language, is what makes a style ([How to Write with Style, via Lumen](https://courses.lumenlearning.com/suny-eng-102-college-writing-ii/chapter/how-to-write-with-style/)). An agent cannot care, but it can borrow the writer's caring: the incident, the argument with a colleague, the benchmark that surprised everyone. Every draft should start from that material, not from the topic.

**Bad.** "In today's cloud-native landscape, managing stateful workloads on Kubernetes presents a unique set of challenges. In this post, we'll delve into how Cozystack addresses these challenges, exploring its storage architecture, its operational model, and its approach to resilience."

**Good.** "Last March a customer lost a PostgreSQL replica because two nodes in the same rack shared a power strip. Kubernetes had scheduled both replicas there, and nothing in the stack knew about the strip. This post explains how Cozystack now spreads replicas across failure domains, and what it still cannot see."

The good version has a speaker, a concrete event, a cause, a promise, and an honest limit. It does not announce that it will delve.

---

## Chapter 2. Sentences

### 2.1 Put the actor in the subject and the action in the verb

Joseph Williams reduced most of clarity to two principles: make the main characters the subjects of your sentences, and make their important actions the verbs ([Williams and Bizup, lesson summary, Yale-NUS handout](https://yale-nus.edu.sg/academics/wp-content/uploads/sites/8/2021/12/Grammar-Style-Actions-Characters.pdf)). A reader understands a sentence fastest when the grammar matches the story: who did what to whom.

The usual enemy is the **nominalization**, a noun made from a verb or adjective: *configuration, utilization, enablement, implementation, reduction, availability*. A nominalization hides the actor and forces a weak verb (*perform, provide, conduct, enable*) to carry the sentence.

| Bad | Good |
|---|---|
| The implementation of automatic failover was performed by the team in Q2. | We added automatic failover in June. |
| Reduction of cold-start latency is achieved through image pre-pulling. | The node pre-pulls images, so pods start in two seconds instead of forty. |
| There was a decision to deprecate the v1alpha1 API. | We deprecated the v1alpha1 API. |
| Utilization of the operator allows for the provisioning of databases by tenants. | Tenants create their own databases through the operator. |

Williams does not ban nominalizations. Some ideas exist only as nouns (*freedom, latency, consensus*), and a nominalization is fine when it refers back to something the previous sentence described as an action: "Kubelet evicts the pod. This eviction then triggers..." The test is whether a real actor is hiding inside the noun ([Michigan Bar Journal plain-English column on Williams](https://www.michbar.org/file/generalinfo/plainenglish/pdfs/92_feb.pdf)).

### 2.2 Active by default, passive on purpose

Orwell's fourth rule says "Never use the passive where you can use the active" ([Politics and the English Language](https://www.orwellfoundation.com/the-orwell-foundation/orwell/essays-and-other-works/politics-and-the-english-language/)). Google's developer style guide gives the working reason: active voice makes clear who performs each action ([Google style highlights](https://developers.google.com/style/highlights)). The plain-language guidelines add that passive sentences often hide responsibility ([digital.gov plain language guide](https://digital.gov/guides/plain-language/writing)).

Geoffrey Pullum's attack on Strunk and White matters here. He shows that *The Elements of Style* misidentifies passives, misstates the grammar, and that its authors broke their own rules ([Pullum, "50 Years of Stupid Grammar Advice"](https://chronicle.com/article/50-Years-of-Stupid-Grammar/25497); [Language Log follow-up](https://languagelog.ldc.upenn.edu/nll/?p=1318)). The lesson is not that passive is good; it is that the passive is a tool with legitimate uses. Use it when:

- the actor is unknown or irrelevant: "The cluster was provisioned in 2023";
- you want to keep the topic of the paragraph in subject position (see 2.3): "The etcd snapshot is then uploaded to S3";
- the actor is obvious and naming it adds noise: "Pods are scheduled by the scheduler" is worse than "Pods are scheduled onto nodes with free GPUs".

Do not use it to avoid saying who made a mistake. "Mistakes were made in the rollout" is the classic evasion. Write "We rolled out the change to all regions at once, and that was the mistake."

### 2.3 Old information first, new information last

George Gopen and Judith Swan showed that readers expect each sentence to begin with something they already know (the **topic position**) and to end with the thing that is new and important (the **stress position**). Context comes first; the reader is then ready to receive what is new ([Gopen and Swan, "The Science of Scientific Writing", American Scientist, 1990](https://www.cs.columbia.edu/~djhsu/coms6998-f17/science-of-writing.pdf)). When a sentence puts new material at the start, the reader has nowhere to attach it. When it ends on a throwaway phrase, the emphasis falls on nothing.

**Bad.** "A 40% drop in p99 latency for cross-zone traffic is what we measured after enabling Cilium's native routing, in our tests."

**Good.** "After we enabled Cilium's native routing, p99 latency for cross-zone traffic fell by 40%."

The second sentence starts from what the reader has just read about (Cilium routing) and ends on the news (the drop). Note also that "in our tests" vanished: if the context already says these are our tests, the qualifier only weakens the stress position.

Chained over a paragraph, the principle creates cohesion: the new information at the end of one sentence becomes the old information at the start of the next. Chapter 3 returns to this.

Two more rules from the same paper:

- **Keep the subject close to its verb.** Everything between the subject and the verb is read as an interruption. "The controller, which after the 0.14 refactor also handles finalizers for orphaned PVCs created by older versions of the chart, reconciles every 30 seconds" makes the reader hold "the controller" in memory for twenty words. Split it.
- **One stress per sentence.** Gopen and Swan argue that a sentence is too long when it has more candidates for emphasis than it has stress positions ([quoted at TU/e](https://www.win.tue.nl/~wstomv/quotes/science-of-scientific-writing.html)). Length in words is a weaker signal. A forty-word sentence that builds to one point reads easily; a fifteen-word sentence with two news items does not.

### 2.4 Vary the length, and know why

The plain-language tradition recommends an average of fifteen to twenty words per sentence and one main idea per sentence ([U.S. DOT, Writing User-Friendly Documents](https://www.transportation.gov/sites/dot.gov/files/docs/Writing%20User-Friendly%20Documents.pdf)). That is an average, not a target for every sentence. Prose in which every sentence is between twelve and eighteen words has the drone of a machine, and the 2026 detection lists already flag it.

The working rule is: long sentences for reasoning and sequence, short ones for verdicts and turns.

> We tried three things before we found the cause: we doubled the kube-apiserver memory, moved etcd to its own disks, and turned off the admission webhooks one by one. None of it helped. The problem was the clock.

Vonnegut notes that Shakespeare and Joyce wrote sentences "almost childlike when their subjects were most profound" ([Vonnegut, rule 3](https://courses.lumenlearning.com/suny-eng-102-college-writing-ii/chapter/how-to-write-with-style/)). Short sentences carry weight because they are rare. A text built only of short sentences carries none.

There is one trap for the writer told to "use short sentences": chopping a connected thought into fragments and deleting the connectives. "Cozystack uses Flux. Flux reconciles HelmReleases. Releases are versioned." This is three facts with no relation. Write "Cozystack installs every component as a Flux HelmRelease, so each one has a version you can pin and roll back."

### 2.5 Use "is" when you mean "is"

Machine prose avoids the copula. It writes "serves as", "stands as", "functions as", "represents", "boasts", "features", "offers" where the plain verb is "is" or "has" ([Wikipedia: Signs of AI writing, avoidance of basic copulatives](https://en.wikipedia.org/wiki/Wikipedia:Signs_of_AI_writing)).

| Bad | Good |
|---|---|
| The management cluster serves as the control plane for all tenants. | The management cluster is the control plane for all tenants. |
| Kamaji boasts support for hosted control planes. | Kamaji runs control planes as pods. |
| This release represents a significant milestone for the project. | This is the first release with a stable API. |

### 2.6 Don't hang a participle off the end

A sentence that ends with "..., highlighting the importance of X" or "..., ensuring that Y" or "..., reflecting the community's commitment to Z" is the single most frequent shape in machine prose. The participle claims a significance the sentence has not earned. Delete it, or turn it into a sentence with an actor and a fact.

**Bad.** "The release adds a new LINSTOR scheduler extender, underscoring our commitment to storage performance."

**Good.** "The release adds a LINSTOR scheduler extender. It places pods on nodes that already hold a replica of their volume, so reads stay local."

---

## Chapter 3. Paragraphs and cohesion

### 3.1 One paragraph, one job

A paragraph answers one question. Its first sentence, sometimes the second, tells the reader what that question is; the rest answers it. Williams calls the opening sentences the "issue" and the rest the "discussion", and he notes that the main point of a paragraph should sit at the end of the issue where readers expect it ([Williams, Style, lesson on coherence; summary in Wooster handout](https://musicsocialexperience.voices.wooster.edu/wp-content/uploads/sites/211/2019/02/Williams-and-Bizup-Style-Lesson-2.pdf)).

Blog paragraphs in technical writing run three to six sentences. A single-sentence paragraph is a deliberate effect, used for a turn in the story; a run of them reads like slides or a LinkedIn post.

### 3.2 Topic strings

Read only the subjects of the sentences in a paragraph. If they name the same few things, the paragraph feels focused. If they change every sentence, it feels scattered even when each sentence is clear. Williams calls the sequence of subjects the **topic string**.

**Scattered.**
"Tenant isolation in Cozystack is achieved with namespaces. Network policies are enforced by Cilium. A separate Kubernetes cluster can also be requested. Resource quotas limit CPU and memory."

Subjects: isolation, policies, cluster, quotas. Four topics, no thread.

**Focused.**
"A Cozystack tenant starts as a namespace. The tenant gets its own Cilium network policies, so its pods cannot reach a neighbour's, and its own resource quota, so it cannot starve one. If that is not enough, the tenant can request a dedicated Kubernetes cluster, which runs its control plane as pods in the parent."

Subjects: tenant, tenant, it, tenant. The reader follows one character through the paragraph.

### 3.3 Transitions carry logic, not decoration

A transition word tells the reader how the next sentence relates to the previous one: cause (*so, because, therefore*), contrast (*but, however, yet*), sequence (*then, after that, first*), example (*for example*), concession (*although, even so*). Use the one that states the real relation. If no relation exists, the sentences probably belong in different paragraphs.

Machine prose uses transitions as rhythm filler: *Additionally, Furthermore, Moreover, Notably, Importantly*. These words are the top of every AI-vocabulary list ([Wikipedia: Signs of AI writing](https://en.wikipedia.org/wiki/Wikipedia:Signs_of_AI_writing)) because they say only "here is another sentence". Replace *Additionally* with *and*, or with nothing. Replace *Notably* with the reason the thing is notable.

The strongest transition is not a word at all. It is the old-to-new chain from 2.3: the end of one sentence names the thing the next sentence starts with.

> The scheduler places the pod on a node with a free GPU. That node, however, has no local copy of the 40 GB model, so the pod spends six minutes pulling it. Those six minutes are the cold start our users complain about.

### 3.4 Pronouns need a clear antecedent

"This" and "it" at the start of a sentence must point to one noun in the previous sentence. "This means that..." after a sentence with three possible referents forces the reader to guess. Add the noun: "This delay means...", "This limit means...".

### 3.5 Lists are for lists

Bullets are for real enumerations: steps to follow, options to choose from, items in a checklist. Reasoning goes in prose, because prose has the connectives that show which point causes which. Ann Handley's advice for content writers and the Google guide agree: use numbered lists for sequences and bulleted lists for sets ([Google style highlights](https://developers.google.com/style/highlights)). Neither recommends turning an argument into fragments with bold lead-ins, which is now one of the strongest visual markers of machine text, together with excessive boldface ([Wikipedia: Signs of AI writing](https://en.wikipedia.org/wiki/Wikipedia:Signs_of_AI_writing)).

**Bad.**
- **Scalability:** Cozystack scales effortlessly.
- **Flexibility:** It supports multiple workloads.
- **Security:** Built-in isolation keeps tenants safe.

**Good.** "We test Cozystack on clusters of up to 120 nodes. Beyond that, the bottleneck is the number of HelmReleases Flux has to reconcile, which we are working on in 1.8."

---

## Chapter 4. Word choice

### 4.1 Plain words

Orwell: "Never use a long word where a short one will do", and "Never use a foreign phrase, a scientific word or a jargon word if you can think of an everyday English equivalent" ([Orwell](https://www.orwellfoundation.com/the-orwell-foundation/orwell/essays-and-other-works/politics-and-the-english-language/)). Gowers condensed his whole book into three precepts: be short, be simple, be human ([Gowers, Plain Words, 1954 contents](https://fadedpage.com/books/20180877/html.php)). The Economist style guide keeps Orwell's rules in its introduction and adds that pomposity and long-windedness "tend to obscure meaning, or reveal the lack of it" ([Economist style guide introduction, archived](https://webarchive.library.unt.edu/web/20141107145111/http://www.economist.com/styleguide/introduction)).

| Instead of | Write |
|---|---|
| utilize, leverage | use |
| facilitate, enable | let, help, allow |
| commence, initiate | start |
| in order to | to |
| prior to | before |
| a number of | some, several, or the number |
| at this point in time | now |
| in the event that | if |
| is able to | can |
| functionality | feature, or name it |
| solution | the product, tool, or what it does |
| robust | name the property: survives node loss, retries, validates input |
| seamless(ly) | delete, or say what no longer needs doing |
| cutting-edge, state-of-the-art | delete, or give the version and date |

Zinsser's diagnosis is the same as Orwell's: "Clutter is the disease of American writing" ([Zinsser, On Writing Well, ch. 2 excerpt](https://scholarblogs.emory.edu/sarahhiginbotham/files/2016/06/Zinsser.pdf)). His cure is to cut every word that does no work, and to suspect every adverb and qualifier.

### 4.2 Jargon: define it or drop it

Technical writing cannot avoid technical terms, and it should not try: "reconcile", "CRD", "etcd quorum" are the precise words. The problem is the **curse of knowledge**, Pinker's name for "the failure to understand that other people don't know what we know", which he calls the chief contributor to opaque writing ([APS Observer](https://www.psychologicalscience.org/observer/the-curse-of-knowledge-pinker-describes-a-key-cause-of-bad-writing); [Harvard Gazette](https://news.harvard.edu/gazette/story/2012/11/exorcising-the-curse-of-knowledge)).

Rules:

- Decide who the reader is before writing. Julia Evans writes for one person, often herself three years earlier, or a friend ([Simon Willison on Julia Evans](https://simonwillison.net/tags/julia-evans/)). That reader determines which terms need a definition.
- Define a term the first time, in a clause, immediately: "Kamaji, a project that runs Kubernetes control planes as ordinary pods, ..."
- Never use internal shorthand: ticket codes, workstream names, your team's nicknames for components. If you would have to explain it in a meeting, explain it in the text or drop it.
- Expand an abbreviation the first time unless every reader of the venue knows it (CNCF readers know "CRD"; a CTO reading a business post may not).
- Explain without condescending. Evans's advice is to state the simple fact without "simply", "just", "obviously" or "as everyone knows" ([Simple explanations without sounding condescending](https://jvns.ca/blog/2020/11/15/simple-explanations-without-sounding-condescending/)).

### 4.3 Concrete beats abstract

Orwell's first test for every sentence is "What am I trying to say?" and his third is "What image or idiom will make it clearer?" Concrete nouns answer both. Replace the category with the instance:

| Abstract | Concrete |
|---|---|
| storage issues | a DRBD resource stuck in `Outdated` after a network partition |
| significant performance gains | build time fell from 14 minutes to 3 |
| various stakeholders | the SRE on call and the customer's DBA |
| enterprise-grade security | tenants cannot read each other's Secrets, and we test that in CI |

Abstractions are allowed after the concrete case has been shown, as the name for a pattern the reader has already seen.

### 4.4 Fresh images or none

Orwell's first rule: "Never use a metaphor, simile or other figure of speech which you are used to seeing in print." In tech writing the worn-out figures are *game-changer, silver bullet, north star, the elephant in the room, moving the needle, a perfect storm, double-edged sword, low-hanging fruit, under the hood* (acceptable once, as a plain idiom), *journey, ecosystem* (when not about an actual ecosystem of projects), *landscape, tapestry*. If you cannot find a fresh image, write the literal statement.

### 4.5 The AI-ism list

The words below are not wrong in themselves. They are flagged because LLMs use them far more often than people do. Kobak and colleagues measured this in 15 million PubMed abstracts: after ChatGPT appeared, *delves* was used 28 times more often than expected, *underscores* 10.9 times and *showcasing* 10.2 times ([Kobak et al., arXiv:2406.07016](https://arxiv.org/abs/2406.07016v5)). The Wikipedia project tracks how the list shifts between model generations; its 2026 entries include *quietly, steady, matters, leverage, practical, multifaceted, prioritize* ([Wikipedia: Signs of AI writing](https://en.wikipedia.org/wiki/Wikipedia:Signs_of_AI_writing)). One such word proves nothing. Three in a paragraph make a reader stop trusting it.

**Words.**

| Flagged | Replace with |
|---|---|
| delve (into) | look at, examine, or just start |
| tapestry, mosaic, symphony | delete the metaphor |
| testament to, a reminder of | shows; or give the evidence |
| landscape, realm, sphere, arena | field, market, or name it |
| navigate (complexity, challenges) | handle, deal with, or say what you did |
| crucial, pivotal, vital, key (as filler) | delete, or say what depends on it |
| robust, comprehensive, holistic | name the property |
| seamless, effortless | say which step disappeared |
| leverage, harness, utilize | use |
| foster, cultivate | build, grow, encourage |
| enhance, elevate, empower, unlock | improve, let; or the number |
| showcase, highlight (verb), underscore | show; or delete the clause |
| boasts, features, offers (for "has") | has, is |
| streamline | simplify; or what got shorter |
| intricate, nuanced, multifaceted | complicated; or name the parts |
| vibrant, thriving (community) | the number of contributors, or delete |
| embark, journey | start; the work, the migration |
| realm of possibilities, endless possibilities | delete |
| ever-evolving, rapidly evolving, dynamic | delete |
| meticulous(ly) | careful; or what you checked |
| game-changer, paradigm shift | say what changed |
| quietly (as in "quietly became the default") | delete |
| additionally, furthermore, moreover | and; also; or nothing |
| notably, importantly, it's worth noting that | delete; state the fact |
| in conclusion, in summary, overall | delete the paragraph or end with a new point |

**Sentence templates.** These are stronger signals than any word.

| Template | Why it marks machine text | Fix |
|---|---|---|
| "It's not X, it's Y." / "This isn't just X. It's Y." | A rhetorical device that models use in nearly every answer; The Atlantic called it the tic hardest to shake ([summary](https://aiweekly.co/alerts/atlantic-ais-its-not-x-its-y-tic-proves-hardest-to-shake)). It also argues with a claim nobody made. | State Y. If someone really believes X, name them. |
| "Not only X, but also Y." | Same family, and it inflates Y. | "X and Y." |
| "No X, no Y, just Z." | Advertising cadence. | Describe Z. |
| Groups of three adjectives or nouns: "fast, reliable and secure" | Models pad to three by default; people list as many as exist ([NCC Group report](https://www.nccgroup.com/media/l5cjcey2/unmasking_techno_sophists.pdf)). | List the real number. Often it is one. |
| "..., highlighting/underscoring/ensuring/reflecting ..." | Unearned significance. | Delete, or make it a sentence with an actor. |
| "In today's fast-paced/ever-evolving world" | Empty scene-setting. | Start with the event. |
| "Whether you're a seasoned engineer or just getting started" | Addresses nobody. | Pick the reader. |
| "Let's dive in." / "Buckle up." | Filler before content. | Begin the content. |
| "Despite these challenges, X continues to thrive" | The Wikipedia "challenges and future prospects" formula. | End on a fact or an open question. |
| "Experts argue", "Many believe", "Industry observers note" | Vague attribution ([Wikipedia](https://en.wikipedia.org/wiki/Wikipedia:Signs_of_AI_writing)). | Name the person and link the source, or say "I think". |
| "Great question!", "I hope this helps", "Let me know if..." | Chat residue. | Delete. |

**Formatting tells.**

- Em dashes. Models overused them from 2022, and the Wikipedia list now files them as a historical tell; Rolling Stone and others note that the evidence was always anecdotal and that writers used dashes long before ([Rolling Stone](https://www.rollingstone.com/culture/culture-features/chatgpt-hypen-em-dash-ai-writing-1235314945/)). The working rule: at most one dash pair per paragraph, and never as the default replacement for a comma, colon or full stop.
- Emoji in headings or as bullet markers in an article. Allowed in a Telegram post, not in a blog post or documentation.
- Title Case Headings On Every Section. See chapter 9.
- Bold on phrases in every paragraph. Bold is for the one term a skimming reader must find.
- Headings in "X and Y: Z" form for every section, and a "Conclusion" or "Key takeaways" section at the end.
- Markdown in places that do not render it (emails, LinkedIn, Slack canvases).

None of these is proof on its own; the NCC Group analysis and the Wikipedia page both warn that single signals are weak and that the list changes with each model generation. The aim is not to dodge a detector. Each item above is also a flaw a good editor would cut from a human draft.

---

## Chapter 5. Voice and tone

### 5.1 Use "I" and "we"

A founder's blog post has an author. Write "I" for your own opinion and experience, "we" for the team or company, and "you" for the reader. Google and Microsoft both tell documentation writers to address the reader as "you" ([Google](https://developers.google.com/style/highlights); [Microsoft brand voice](https://learn.microsoft.com/style-guide/brand-voice-above-all-simple-human)). In documentation Google prefers "you" to "we"; in a blog post "we" is the honest subject, because "we" did the work.

Avoid the faceless subjects that stand in for a person: "the team", "the project", "Ænix" in the third person inside a post signed by an Ænix founder, "one might argue", "it is believed".

**Bad.** "The decision was made to replace MetalLB with Cilium's L2 announcements."
**Good.** "We replaced MetalLB with Cilium's L2 announcements, because we were tired of debugging two different ARP implementations."

### 5.2 Have an opinion and say it once

Pinker's classic style assumes the writer has seen something and is confident enough to show it. Ritual hedging (*may potentially*, *could possibly*, *it seems that*, *arguably*, *in some cases*) is the opposite. Hedge only where you have a real reason, and state the reason: "This holds for clusters with fewer than 200 nodes; we have not tested larger ones."

The rule from the owner's house style applies: state a limitation once, as an engineering fact, without apology or defensive framing. Do not write "To be clear, this is just my opinion" or "A note on honesty". The reader knows a signed post is the author's opinion.

Disagreement is a strong source of voice. Name the view you disagree with and its holder, quote it fairly, then argue. "Kelsey Hightower once said that Kubernetes is a platform for building platforms. I agree, and Cozystack is our attempt to finish that sentence" is human. "Some argue that Kubernetes is too complex" is not.

### 5.3 Confidence without hype

Hype is the claim the text has not earned. "Revolutionary", "next-generation", "unparalleled", "blazing fast" and "the ultimate" are adjectives in place of evidence. Microsoft's guide asks for "bigger ideas, fewer words" ([Microsoft brand voice](https://learn.microsoft.com/style-guide/brand-voice-above-all-simple-human)); Google's asks for a tone that is "friendly and conversational, but not frivolous" and forbids announcing features before they ship ([Google](https://developers.google.com/style/highlights)).

Confidence comes from specifics. "Live migration of a 64 GB VM between racks takes 11 seconds of downtime on our lab cluster, measured with ping at 100 ms intervals" is more confident than "industry-leading live migration", because the writer is willing to be checked.

Describe the product by what it is and does. For Cozystack, house style is "a platform for building clouds", never "a cloud".

### 5.4 Humour

Humour in a technical post is a short aside that shows the writer is a person: a self-deprecating line about a bug, an honest reaction to an absurd error message. It is never a pun in the title, a meme image, or a joke that needs the reader to share the writer's in-group. One per section is plenty. Research projects written as jokes (a Kubernetes distribution on spreadsheets, for instance) are presented seriously: the humour lives in the premise, and the prose treats the premise as an engineering problem. Deadpan works better than winking.

### 5.5 Sound like yourself

Vonnegut's fifth rule is "Sound like yourself", and Microsoft's "Write like you speak" makes the same point for product text ([Vonnegut, via Lumen](https://courses.lumenlearning.com/suny-eng-102-college-writing-ii/chapter/how-to-write-with-style/); [Microsoft style guide](https://learn.microsoft.com/style-guide/welcome/)). A useful test for an agent drafting in someone's name: would this person say this sentence out loud at a meetup? If they would not say "we're thrilled to unveil", do not write it.

---

## Chapter 6. Structure of an article

### 6.1 The hook is a fact, not a frame

The first paragraph decides whether anyone reads the second. Open with the most interesting concrete thing you have: an incident, a number, a surprising result, a question the reader already has. Do not open with the state of the industry, a dictionary definition, or a promise of what the article will cover.

**Bad openings.**
- "Kubernetes has become the de facto standard for container orchestration."
- "In this article, we will explore the challenges of running GPUs on Kubernetes."
- "As organizations continue their cloud-native journey..."

**Good openings.**
- "A single misconfigured MIG profile cost one of our users four of their eight H100s for a week."
- "We deleted 9,000 lines of Helm templates last month and nobody noticed. That was the point."
- "Can you run a production Kubernetes cluster on three Raspberry Pis? We tried, and the answer depends on what you mean by production."

### 6.2 Say why the reader should care, early

Within the first two or three paragraphs, tell the reader what they get: what they will be able to do, decide or understand after reading. This is not "In this post we will cover A, B and C"; it is a statement of value. "If you run stateful workloads on bare metal, this is how to stop losing replicas to correlated failures." Put the "why" before the "how" and the details after both.

### 6.3 The story arc

Good technical posts are stories with a problem, attempts, a discovery and a result. John McPhee spends a whole essay of *Draft No. 4* on structure: he decides the shape of a piece before writing it, and the shape comes from the material, not from a template ([Nieman Storyboard review](https://niemanstoryboard.org/stories/draft-no-4-the-legendary-john-mcphees-master-class-in-the-writers-craft/)). Julia Evans's posts work because they follow her actual learning: what she did not understand, what she tried, what turned out to be true ([How do you write blog posts?](https://jvns.ca/blog/2016/05/22/how-do-you-write-blog-posts/); [Blog about what you've struggled with](https://jvns.ca/blog/2021/05/24/blog-about-what-you-ve-struggled-with/)). Note her caveat: the post is about the solution, not the struggle; "I find Rust hard" helps nobody.

Shapes that work for engineering posts:

- **Incident:** what broke, how we noticed, what we thought, what it was, what we changed, what we still cannot prevent.
- **Build log:** the goal, the first naive version, where it failed, the fix, the result with real output.
- **Comparison:** the decision the reader faces, the criteria, how each option behaved in a real test, the choice and why.
- **Argument (essay or talk):** a claim, the strongest objection, evidence, what follows if the claim is right.

A conference talk script uses the same arcs with more signposting, because listeners cannot scroll back: say where you are going in one sentence, and remind them at each turn ("So that was the network. The storage was worse.").

### 6.4 Finish every story you start

If a post mentions an argument, a plan, a bug, a bet, a lawsuit or a customer's complaint, the reader wants to know how it ended. Unresolved threads read as either carelessness or concealment. Before publishing, list every story opened in the text and check that each one has an ending, even if the ending is "we still don't know, and here is what we are watching".

### 6.5 End without a summary

The machine ending restates the article: "In conclusion, Cozystack offers a robust, flexible and secure platform for..." The Wikipedia catalogue lists such outline-like conclusions, and section summaries in general, among the signs of AI text ([Wikipedia](https://en.wikipedia.org/wiki/Wikipedia:Signs_of_AI_writing)). A reader who has just finished the article does not need it repeated.

End instead with one of:

- the result, stated plainly ("The cluster has run for 90 days without a split brain");
- the next concrete step and where to follow it ("The scheduler extender ships in 1.8; the PR is open");
- the open question you still have;
- a call to action that is specific: the command to try, the issue to comment on, the meeting to join.

Zinsser's advice on endings is to stop when you are ready to stop; the perfect ending should take the reader slightly by surprise and yet seem exactly right ([Zinsser, On Writing Well, archive.org](https://archive.org/2/items/OnWritingWell/on-writing-well.pdf)). A blog post for cozystack.io ends with the standard "Join the community" section; that is navigation, not a summary, and it comes after the real ending.

### 6.6 What not to add

Leave out sections the reader did not need: "Security considerations", "Cost considerations", "Future outlook", "Challenges", "Key takeaways", "FAQ", "Sources" headings with three generic links. Each of these is a slot a model fills by habit. Include a section only if you have something specific for it.

---

## Chapter 7. Technical content

### 7.1 Show real commands and real output

A reader trusts a post that lets them reproduce the result. Show the exact command and the exact output, trimmed but not invented. Mark trims with `...`. Never fabricate output; if you did not run it, do not show it.

**Bad.**
"Simply apply the manifest and your database will be up and running in no time."

**Good.**
```console
$ kubectl --context lab apply -f postgres.yaml
postgres.apps.cozystack.io/demo created
$ kubectl --context lab get postgres demo
NAME   READY   VERSION   AGE
demo   True    17.2      48s
```
"The database was ready in 48 seconds. Most of that time was spent pulling the image; on a node that already had it, the same command took 9 seconds."

Note the sentence after the block. Output without interpretation leaves the reader to guess which line matters. Say what to look at.

For anything visual (a dashboard, a UI flow, an install in a terminal), use a real screenshot or a recorded terminal session, not a drawn diagram. Drawn diagrams are for architecture you cannot screenshot.

### 7.2 Numbers must mean something

A number is useful only with a unit, a baseline and a reason to care. "Latency improved by 37%" says little; 37% of what, measured how, compared with what, and does it matter?

| Bad | Good |
|---|---|
| Performance improved by 3x. | Restoring a 200 GB volume from S3 took 41 minutes in 1.6 and 13 minutes in 1.7, because restores now run four streams in parallel. |
| Supports thousands of tenants. | We run 1,400 tenants on one management cluster in production. The limit we hit first is etcd object count, at about 2,000. |
| 99.99% availability. | Over the last 12 months the API was unavailable for 41 minutes in total, all during one etcd upgrade. |

Round numbers to the precision that matters (13 minutes, not 12.83). Give the environment once: hardware, versions, cluster size. Do not cite a number you cannot source; if it is an estimate, say whose and how.

### 7.3 Explain the idea before you name it

Readers attach a new term to an understanding they already have. Give them the understanding first, then the label. This is the curse-of-knowledge cure in miniature ([Pinker, via Harvard Gazette](https://news.harvard.edu/gazette/story/2012/11/exorcising-the-curse-of-knowledge)).

**Bad.** "Cozystack uses a hosted control plane model via Kamaji with a konnectivity-based data path."

**Good.** "In Cozystack a tenant's Kubernetes control plane does not run on the tenant's own machines. The API server, scheduler and controller manager run as ordinary pods in the management cluster, and only the worker nodes belong to the tenant. This arrangement is called a hosted control plane; Cozystack implements it with Kamaji."

### 7.4 Code font, links, and precision

Put commands, flags, file names, resource kinds and field names in code font: `kubectl`, `--context`, `values.yaml`, `HelmRelease`, `spec.replicas` ([Google style highlights](https://developers.google.com/style/highlights)). Link to the exact thing: the PR, the issue, the doc section, the release. Link text describes the destination ("the upgrade guide"), never "here" or "this link".

Put the condition before the instruction: "If you use LINSTOR, set `replicas: 3`" rather than "Set `replicas: 3` if you use LINSTOR" ([Google](https://developers.google.com/style/highlights)). The reader who does not use LINSTOR can stop reading at the comma.

### 7.5 Avoid fake precision and fake generality

Two machine habits damage technical content. The first is generic examples: `my-app`, `example.com`, "a typical workload". Use a real, plausible one from the domain: a PostgreSQL cluster with three replicas, a vLLM deployment serving a 70B model. The second is invented specifics: version numbers, flags or benchmarks that sound right but were never checked. Every flag in a code block must exist in the version you name.

---

## Chapter 8. Release notes and announcements

### 8.1 Three different texts

A release produces three texts with different readers.

1. **Changelog.** For operators upgrading. A list, grouped by type (breaking changes, features, fixes), each item one line with a link to the PR. Imperative or past tense, consistent within the file. No adjectives.
2. **Release notes / upgrade guide.** For operators deciding whether and how to upgrade. Breaking changes first, each with the exact migration step. Then notable features, each with one or two sentences on what changes for the user.
3. **Announcement post.** For the community, users evaluating the project, and the press. Prose. Explains what is new, why it matters, how it works, with commands, output and screenshots.

Do not reuse one text for all three. A changelog pasted into a blog post is unreadable; a blog post used as release notes hides the breaking change in paragraph six.

### 8.2 Writing a changelog line

Each line names the user-visible change, not the code change.

| Bad | Good |
|---|---|
| Refactored reconcile loop in tenant controller. | Tenant deletion no longer hangs when a namespace has a stuck finalizer (#1234). |
| Bump cilium to 1.17.2. | Update Cilium to 1.17.2, which fixes dropped packets on nodes with more than 64 CPUs (#1240). |
| Various bug fixes and improvements. | (Never write this. List them or say nothing.) |

### 8.3 The announcement post

Structure that works:

1. **Opening paragraph:** the release, and the one change that matters most to most readers, with its benefit in plain words.
2. **Breaking changes**, if any, early and plainly, with a link to the upgrade guide. Hiding them costs more trust than any feature earns.
3. **One section per significant change**, headed by what the user can now do ("Back up virtual machines to S3", not "Velero integration"). Each section: what it is, why we built it (often a user request or incident), how it works, a command or screenshot, known limits.
4. **Smaller changes** as a short list with links.
5. **Thanks** to contributors by name or handle, specific where possible ("thanks to @alice for the ARM64 builds").
6. **Where to get it** and **how to talk to us**.

Follow semantic versioning and say what the version number means for the reader: a minor release with no breaking changes can be applied in place.

### 8.4 Words to avoid in announcements

*Thrilled, excited, proud, delighted* to announce: once, at most, and better never; the reader cares about the release, not your feelings about it. *Exciting new features*: the reader decides. *Game-changing, revolutionary, next-level*: see chapter 4. "We're pleased to announce the release of Cozystack 1.7" becomes "Cozystack 1.7 is out. Tenants can now back up their virtual machines to any S3 bucket from the dashboard."

Do not include exact performance numbers in a pull request or changelog unless they describe a breaking change; put measured numbers in the announcement post, with the method.

---

## Chapter 9. Headlines and titles

### 9.1 Sentence case

Use sentence case for titles and headings: capitalize the first word and proper nouns only. Google and Microsoft both require it ([Google style highlights](https://developers.google.com/style/highlights); [Microsoft style guide](https://learn.microsoft.com/style-guide/welcome/)). Sentence case reads as a statement by a person; Title Case On Every Word reads as a marketing template and is one of the formatting tells of generated text.

**Bad.** "Unlocking The Power Of GPU Sharing In Kubernetes"
**Good.** "How we share one H100 between four tenants"

Proper nouns keep their own capitals: Kubernetes, Cilium, LINSTOR, PostgreSQL, Talos.

### 9.2 Informative, not clever

A title tells the reader what they will learn or what happened. A heading inside the article tells them what the section says. A reader skimming only the headings should get the argument.

| Bad (label or tease) | Good (statement) |
|---|---|
| Storage | Why we replicate volumes at the block level |
| The Journey Begins | Our first attempt: one cluster per customer |
| A New Era for Tenancy | Tenants can now run their own Kubernetes clusters |
| Navigating the Complexity of Multi-Cluster Networking | How pods in two clusters reach each other without a VPN |
| Time That Can Be Stopped | Pausing virtual machines without losing their memory |

The last example in the bad column is the "poetic noun phrase" that models produce for headings. It sounds like a book chapter and says nothing.

Title forms that work for technical posts: "How we X", "Why X", "X without Y", "What happened when X", "X in N minutes" (only if true), a plain statement of the news ("Cozystack 1.7: VM backups to S3"). Avoid questions you do not answer, numbered listicles unless the post is a list, and colons followed by a subtitle on every heading.

### 9.3 Length and keywords

Keep titles under about 70 characters so search results do not truncate them. Put the most specific word (the product, the technology) early. Do not stuff keywords; one clear noun phrase is enough.

---

## Chapter 10. Editing checklist and self-review procedure

Writing is rewriting. McPhee's title, *Draft No. 4*, refers to the number of drafts he needs before a piece feels right ([Nieman Storyboard](https://niemanstoryboard.org/stories/draft-no-4-the-legendary-john-mcphees-master-class-in-the-writers-craft/)). Anne Lamott's *Bird by Bird* defends the bad first draft as the only way to get to a good third one, and Ann Handley's *Everybody Writes* calls it The Ugly First Draft: write it fast, then edit hard ([Everybody Writes, ch. 9, O'Reilly](https://oreilly.com/library/view/everybody-writes-your/9781118905616/c09.xhtml)). Graham drafts quickly and then spends days cutting ([Write Simply](https://paulgraham.com/simply.html)). The procedure below turns that advice into passes. Each pass looks for one kind of problem; trying to catch everything at once catches little.

### Pass 0. Before writing

- Who is the one reader? What do they know? What should they be able to do afterwards?
- What is the single point, in one sentence? If you cannot write it, you are not ready.
- What concrete material do you have: incident, output, numbers, screenshots, quotes? If none, collect it first.

### Pass 1. Structure

- Does the first paragraph contain a concrete fact and tell the reader why to keep reading?
- Can you read only the headings and get the argument? Are they in sentence case?
- Is every story opened in the text closed?
- Is there a section the reader did not need (generic security, outlook, summary)? Cut it.
- Does the ending add something, or does it repeat? If it repeats, cut back to the last paragraph that adds something.

### Pass 2. Paragraphs

- Does each paragraph do one job, stated in its first sentence or two?
- Read only the subjects of each paragraph's sentences. Is there a clear topic string?
- Are bullets used only for real lists? Is reasoning in prose?

### Pass 3. Sentences

- Find every nominalization (*-tion, -ment, -ance, -ity, -ing* as a noun). Is there a hidden actor? Rewrite with the actor as subject.
- Find every passive. Is it hiding responsibility? Rewrite.
- Does each sentence start with something known and end on the new point?
- Are subject and verb within a few words of each other?
- Does the rhythm vary? Find three consecutive sentences of similar length and shape, and change one.
- Find every sentence shorter than seven words. Is it a deliberate verdict, or a fragment of a connected thought that lost its connective?

### Pass 4. Words

- Search the text for every item in the AI-ism list (4.5). Replace or delete each one. The table can be turned into a grep pattern; agents should run it.
- Search for *very, really, quite, just, simply, actually, basically, truly, incredibly, extremely, highly*. Delete most.
- Search for *which, that, it, this* at sentence starts. Does each have a clear antecedent?
- Check every term a newcomer might not know. Is it defined before or right where it first appears?
- Count em dashes. More than one pair per paragraph? Replace with commas, colons, parentheses or full stops.

### Pass 5. Facts and technical content

- Run every command shown, or remove it. Paste real output.
- Every number: unit, baseline, method, source.
- Every link resolves to the specific thing named.
- Every version, flag and API field exists in the version the post names.
- Names of people and projects are spelled as their owners spell them.

### Pass 6. Read aloud

Read the whole text aloud, or use text-to-speech if you must. Mark every place you stumble, run out of breath, or would never say the sentence to a colleague. Rewrite those. This is the single most effective check for machine cadence, because spoken English rejects "underscoring the pivotal role of" immediately.

### Pass 7. Cut ten percent

Stephen King's well-known formula from *On Writing* is "second draft = first draft minus 10%". Vonnegut's fourth rule is "Have the guts to cut": delete any sentence that does not shed new light on the subject, however good it sounds. Graham: cutting makes the remaining text easier to read. Count the words, then cut until you are ten percent under. The first things to go are restatements, throat-clearing introductions, and qualifiers.

### Pass 8. Read as an outsider

Read the text once more as someone who knows nothing about your project: a CTO who has never heard of Cozystack, an engineer from a different stack. Where do they get lost? What do they need explained? What do they not care about? Fix those places. Do not hand the text over until you have done this pass.

### Machine-checkable rules for an agent or CI

An agent can apply these mechanically to a Markdown draft before a human reads it.

| Check | Method | Threshold |
|---|---|---|
| AI-ism vocabulary | case-insensitive regex from table 4.5 | 0 in titles and headings; at most 1 per 500 words in body |
| Negative parallelism | regex `\b(not|isn't|aren't)\b[^.]{0,60}\b(it's|but)\b`, `not only` | review every hit |
| Trailing participle | regex `, (highlighting|underscoring|ensuring|reflecting|showcasing|emphasizing|fostering)\b` | 0 |
| Em dashes | count `—` per paragraph | at most 2 |
| Title case headings | heading where more than half of non-stopwords are capitalized and are not known proper nouns | 0 |
| Emoji in headings | Unicode emoji range in `^#+ ` lines | 0 (blog, docs) |
| Bold density | `**...**` count per 1,000 words | at most 5 |
| Bulleted bold lead-ins | lines matching `^- \*\*[^*]+:\*\*` | review; usually rewrite as prose |
| Summary ending | last heading matches `conclusion|summary|key takeaways|final thoughts|wrapping up` | 0 |
| Sentence-length variance | standard deviation of sentence length per paragraph | flag paragraphs with SD < 4 words |
| Unexpanded acronyms | all-caps tokens of 2–6 letters not in an allowlist and not expanded earlier | review |
| Hype adjectives | `revolutionary|game-chang|cutting-edge|world-class|best-in-class|next-gen|blazing` | 0 |
| "Simply/just/easily" before an instruction | regex | 0 |

Tools such as Vale can encode these rules as a style package and run them in CI on Markdown files; write the package from the tables above rather than relying on a generic "AI detector", whose verdicts are unreliable and change with each model generation.

---

## Chapter 11. Pitfalls for Russian speakers

A Russian engineer's English usually has correct vocabulary and wrong structure. The errors are predictable, because they come from Russian grammar and from Russian technical and bureaucratic style. Native readers notice them immediately, and they make the text sound translated even when it is not. The patterns below are the most frequent ones in technical and business writing.

### 11.1 Articles

Russian has no articles, so Russian speakers either drop them or scatter them at random. The basic logic:

- **a/an** introduces a countable thing the reader has not met yet, or one of a kind: "We found a bug in the scheduler."
- **the** points to a specific thing the reader can identify: one already mentioned, unique in context, or defined by what follows: "The bug was in the scoring plugin." "The API server on the management cluster."
- **no article** with plural or uncountable nouns used in general: "Operators reconcile state." "Storage is the hard part."

Common errors:

| Wrong | Right |
|---|---|
| We deployed cluster on bare metal. | We deployed a cluster on bare metal. |
| Kubernetes is the container orchestrator. (meaning one of many) | Kubernetes is a container orchestrator. |
| The Kubernetes | Kubernetes (proper names of products take no article) |
| We use the Cilium for the networking. | We use Cilium for networking. |
| Main problem is latency. | The main problem is latency. |
| In the production we saw... | In production we saw... |

Superlatives and ordinals take *the*: "the first release", "the fastest path". "Most" meaning "the majority" takes no article: "Most users never change the default."

### 11.2 Calques of Russian phrases

| Russian | Calque (wrong) | English |
|---|---|---|
| сделать вывод | make a conclusion | draw a conclusion, conclude |
| принять решение | accept a decision | make a decision, decide |
| уделить внимание | pay attention on | pay attention to |
| обратить внимание | turn attention | note, notice |
| в рамках проекта | in the frames of the project | as part of the project, in the project |
| на данный момент | on the current moment | now, currently, at the moment |
| в целом | in whole | overall, in general |
| с точки зрения | from the point of view of performance | for performance, in terms of performance |
| решение (продукт) | a solution | a product, a tool, a platform; or name it |
| функционал | functional | functionality, features |
| актуальный | actual | current, up to date, relevant |
| эксплуатация | exploitation | operation, running in production |
| позволяет делать | allows to do | lets you do, allows you to do, makes it possible to do |
| дать возможность | give a possibility | let, enable |
| согласно документации | according to documentation | according to the documentation, the docs say |
| нагрузка | loading | load |
| информации много | many informations | a lot of information |
| ПО | softwares | software |
| оборудование | equipments | equipment, hardware |
| обучение | learnings | training, lessons (if countable) |
| что касается | what concerns | as for, regarding |
| во-первых | firstly, ... secondly, ... thirdly | first, second; or just prose |
| кейс (пример) | case | example, customer story, use case (only for "use case") |
| релизнуть, задеплоить | (in prose) | release, deploy |
| мы хотим поделиться | we want to share with you | here is; or start with the content |

"Allow" and "let" need an object in English: "Cozystack allows tenants to create clusters", never "allows to create clusters".

### 11.3 Word order and information structure

Russian moves new information to the end freely by reordering words. English has fixed subject-verb-object order and uses other means: passive, "there is", fronting a phrase, or splitting the sentence. Russian speakers often produce sentences with the time and place at the front and the subject buried:

**Wrong-sounding.** "In the version 1.7 was added support of backups."
**Right.** "Version 1.7 adds support for backups." Or: "In version 1.7 we added backups."

Adverbs of frequency go before the main verb, not at the start or end by default: "We usually run upgrades on Tuesdays", not "Usually we run upgrades on Tuesdays usually." "Also" goes before the main verb: "Cozystack also supports...", not "Also Cozystack supports..." at the start of every sentence.

Reported questions do not invert: "We checked why the pod restarted", not "We checked why did the pod restart."

### 11.4 Bureaucratic register

Russian technical writing inherits officialese: impersonal constructions, chains of genitives, verbal nouns. Transferred to English, it produces exactly the nominalized, actorless style of chapter 2.

**Calque of officialese.** "Implementation of the mechanism of automatic scaling of the number of replicas of the service is performed by the controller."
**English.** "The controller adds and removes replicas automatically."

Chains of "of" (*the configuration of the network of the cluster of the tenant*) become compound nouns or possessives in English: "the tenant cluster's network configuration", or better, a sentence with a verb.

Impersonal Russian constructions (*было принято решение, планируется, предполагается*) become sentences with "we": "We decided", "We plan to", "We expect".

### 11.5 Tense and aspect

- **Present perfect** for results that matter now, without a specific past time: "We have added backups" (they exist now). **Past simple** with a time or in a narrative: "We added backups in March." Do not write "We have added backups in March."
- **Present simple** for how software behaves: "The controller watches HelmReleases." Not "is watching" unless it is happening right now in a narrative.
- **Will** is overused in Russian-English docs: "The pod will be scheduled on the node" becomes "The scheduler places the pod on the node". Use future only for the future.
- Release notes: past simple or present ("Fixed", "Adds"), consistently.

### 11.6 Prepositions

| Wrong | Right |
|---|---|
| depends from | depends on |
| consists from | consists of |
| according with | according to / in accordance with |
| different with | different from |
| on the conference | at the conference |
| in the Internet | on the Internet |
| at the GitHub | on GitHub |
| discuss about | discuss (no preposition) |
| explain me | explain to me |
| similar with | similar to |
| arrive to | arrive at / in |
| on the picture / screenshot | in the picture / screenshot |

### 11.7 Punctuation

- Russian puts a comma before every subordinate clause; English does not. "We think, that Kubernetes is..." is wrong: "We think that Kubernetes is..."
- Restrictive "that" clauses take no comma; non-restrictive "which" clauses do: "The node that failed was in rack 3" vs "Node 7, which failed, was in rack 3."
- English uses the serial (Oxford) comma in American tech style: "Cilium, LINSTOR, and KubeVirt" ([Google](https://developers.google.com/style/highlights)).
- Quotation marks are "straight or curly double", not «ёлочки» or „лапки“.
- No space before a colon, question mark or percent sign in English ("40%", not "40 %").
- Decimal point, not comma: "1.5 GB". Thousands separator is a comma: "12,000 pods".
- The Russian dash between subject and predicate ("Kubernetes — это оркестратор") has no English equivalent; write "is".

### 11.8 Tone differences

Russian technical prose tolerates more bluntness in criticism and more formality in self-presentation than English does. English technical blogs expect the reverse: informal about yourself ("we got this wrong"), careful when criticizing others ("I think X's approach has a cost they don't mention"). "It is obvious that" and "as everybody knows" sound arrogant in English. "Dear colleagues" opens a letter, not a blog post.

---

## Appendix. Annotated reading list

**Orwell, George. "Politics and the English Language" (1946).** The source of the six rules and the scrupulous writer's questions. Short enough to reread yearly. Its examples of bad prose could have been generated in 2024. [orwellfoundation.com](https://www.orwellfoundation.com/the-orwell-foundation/orwell/essays-and-other-works/politics-and-the-english-language/)

**Strunk, William, and E. B. White. *The Elements of Style*.** Useful as a list of cuttable words ("omit needless words") and dangerous as a grammar. Read together with **Pullum, Geoffrey K. "50 Years of Stupid Grammar Advice" (Chronicle of Higher Education, 2009)**, which shows that its rules on the passive and on usage are often wrong and that its authors ignored them. Take the spirit, not the rules. [Chronicle](https://chronicle.com/article/50-Years-of-Stupid-Grammar/25497); [Language Log](https://languagelog.ldc.upenn.edu/nll/?p=1318)

**Williams, Joseph M., and Joseph Bizup. *Style: Lessons in Clarity and Grace* (12th ed.).** The most practical book on the sentence: characters as subjects, actions as verbs, old before new, topic strings, concision. Chapters 2 and 3 of this textbook are mostly Williams. [Yale-NUS handout](https://yale-nus.edu.sg/academics/wp-content/uploads/sites/8/2021/12/Grammar-Style-Actions-Characters.pdf)

**Gopen, George D., and Judith A. Swan. "The Science of Scientific Writing" (American Scientist, 1990).** Topic and stress positions, subject-verb distance, and why readers misread. Twelve pages; written for scientists, directly applicable to engineering posts. [PDF](https://www.cs.columbia.edu/~djhsu/coms6998-f17/science-of-writing.pdf)

**Pinker, Steven. *The Sense of Style* (2014).** Classic style as a stance; the curse of knowledge as the main cause of bad writing; a sane, evidence-based treatment of usage disputes. [Harvard Gazette](https://news.harvard.edu/gazette/story/2012/11/exorcising-the-curse-of-knowledge); [APS Observer](https://www.psychologicalscience.org/observer/the-curse-of-knowledge-pinker-describes-a-key-cause-of-bad-writing)

**Zinsser, William. *On Writing Well*.** Clutter, simplicity, unity, the lead and the ending, and how to write about technical subjects for non-specialists. The chapters on leads and endings are the best on the subject. [Excerpt](https://scholarblogs.emory.edu/sarahhiginbotham/files/2016/06/Zinsser.pdf)

**Gowers, Ernest. *Plain Words* (1948; revised by Rebecca Gowers, 2014).** Written for British civil servants fighting officialese, which makes it the best book for Russian speakers whose English inherited officialese. [Penguin](https://www.penguin.co.uk/books/184520/plain-words/9780241960356.html)

**Federal Plain Language Guidelines (2011) and digital.gov plain language guides.** Government guidance on "you", active voice, short sentences and one idea per sentence, with before-and-after examples. [digital.gov](https://digital.gov/guides/plain-language/writing)

**The Economist. *Style Guide*.** Orwell's rules in practice, plus the most useful list of overused and misused words in British journalism. [archived introduction](https://webarchive.library.unt.edu/web/20141107145111/http://www.economist.com/styleguide/introduction)

**Google developer documentation style guide.** Sentence case, second person, active voice, conditions before instructions, code font, link text, global audience. The reference for documentation and for the technical parts of blog posts. [developers.google.com/style](https://developers.google.com/style/highlights)

**Microsoft Writing Style Guide.** "Bigger ideas, fewer words", "write like you speak", "get to the point fast", sentence-style capitalization; a good word list for UI and product text. [learn.microsoft.com/style-guide](https://learn.microsoft.com/style-guide/welcome/)

**Graham, Paul. "Write Simply" and other essays (paulgraham.com).** The case for plain words from a writer whose essays reached millions of engineers. Read also "Writing, Briefly" and "How to Write Usefully". [Write Simply](https://paulgraham.com/simply.html)

**Evans, Julia. Blog posts on writing (jvns.ca).** How a working engineer writes posts that people read: from real confusion, for one reader, with simple explanations that do not condescend. Start with "Blogging principles" and "Some tactics for writing in public". [How do you write blog posts?](https://jvns.ca/blog/2016/05/22/how-do-you-write-blog-posts/); [Tactics for writing in public](https://jvns.ca/blog/2023/08/07/tactics-for-writing-in-public/); [Simple explanations](https://jvns.ca/blog/2020/11/15/simple-explanations-without-sounding-condescending/). Also worth reading: Dan Luu's notes on why his writing works ([danluu.com](https://danluu.com/writing-non-advice/)).

**Vonnegut, Kurt. "How to Write with Style" (1980, reprinted 1985).** Eight rules on one page: find a subject you care about, do not ramble, keep it simple, have the guts to cut, sound like yourself, say what you mean, pity the readers. [Lumen](https://courses.lumenlearning.com/suny-eng-102-college-writing-ii/chapter/how-to-write-with-style/); [The Marginalian](https://www.themarginalian.org/2013/01/14/how-to-write-with-style-kurt-vonnegut/)

**Lamott, Anne. *Bird by Bird* (1994).** The chapter on bad first drafts gives permission to write fast and fix later; the chapter on perfectionism explains why agents and people both stall.

**Handley, Ann. *Everybody Writes* (2014; 2nd ed. 2022).** Writing for marketing without sounding like marketing: The Ugly First Draft, writing for one reader, cutting. Useful for announcements and landing pages. [O'Reilly, ch. 9](https://oreilly.com/library/view/everybody-writes-your/9781118905616/c09.xhtml)

**McPhee, John. *Draft No. 4: On the Writing Process* (2017).** Structure as the first decision, the many-draft process, and fact-checking, from a New Yorker writer who made geology readable. [Nieman Storyboard](https://niemanstoryboard.org/stories/draft-no-4-the-legendary-john-mcphees-master-class-in-the-writers-craft/)

**Wikipedia: Signs of AI writing.** The most detailed, continuously updated catalogue of machine-text patterns, maintained by editors who remove generated content. Read the vocabulary-by-era list and the section on ineffective indicators. [en.wikipedia.org](https://en.wikipedia.org/wiki/Wikipedia:Signs_of_AI_writing)

**Kobak, Dmitry, et al. "Delving into LLM-assisted writing in biomedical publications through excess vocabulary" (arXiv 2406.07016, 2024–2025).** Measured evidence, from 15 million abstracts, that words such as *delves*, *underscores* and *showcasing* surged after ChatGPT. The source for treating vocabulary as a statistical tell. [arXiv](https://arxiv.org/abs/2406.07016v5)

**Commentary on machine-writing tells, 2025–2026.** The Atlantic on "It's not X, it's Y" ([summary](https://aiweekly.co/alerts/atlantic-ais-its-not-x-its-y-tic-proves-hardest-to-shake)); Rolling Stone on the em dash ([rollingstone.com](https://www.rollingstone.com/culture/culture-features/chatgpt-hypen-em-dash-ai-writing-1235314945/)); the Dead Language Society on the classical rhetorical roots of these patterns ([deadlanguagesociety.com](https://www.deadlanguagesociety.com/p/rhetorical-analysis-ai)); NCC Group on template phrases and the rule of three as weak signals ([PDF](https://www.nccgroup.com/media/l5cjcey2/unmasking_techno_sophists.pdf)). Together they show that the tells are human devices used without judgment, which is why the fix is editing, not evasion.

### Where the sources disagree

- **Passive voice.** Orwell and Strunk and White say avoid it; Pullum, Pinker and Williams say use it when it keeps the topic in subject position or the actor is irrelevant. This book follows the second view with an active default.
- **Sentence length.** Plain-language guides give averages (15–20 words); Gopen and Swan say the count of stress candidates matters more than words. Use the average as a warning light and the stress rule as the fix.
- **Em dashes.** Detection lists flagged them; writers and editors object that dashes are ordinary punctuation. The rule here limits density instead of banning them.
- **Rule of three.** Classical rhetoric recommends triads; detection lists flag them. List the true number of items. When there really are three, write three.
- **"We" vs "you".** Google's documentation guide prefers "you" over "we"; blog posts need "we" because a team did the work. Use "you" for instructions and "we" for narrative.
