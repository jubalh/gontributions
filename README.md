[![Build Status](https://github.com/jubalh/gontributions/actions/workflows/build.yml/badge.svg)](https://github.com/jubalh/gontributions/actions)
[![Go Reference](https://pkg.go.dev/badge/github.com/jubalh/gontributions.svg)](https://pkg.go.dev/github.com/jubalh/gontributions)
[![Go Version](https://img.shields.io/github/go-mod/go-version/jubalh/gontributions)](go.mod)
[![License](https://img.shields.io/github/license/jubalh/gontributions)](LICENSE)

# gontributions

*open source contributions lister*

This program lists your open source contributions.
They get printed on your terminal when running the program.
Additionally an HTML page gets created. There are some templates in the `templates` directory. Feel free to add your own and create a pull request to this repository.

One reason I wrote this is to serve as a backup tool. Sometimes you contribute to a project and then upstream suddenly deletes the repository. *gontributions* keeps full local clones of your projects so that:

* You still have your own copy of the code.
* You can still count your commits and track your contributions.

We want to track the various ways one can contribute to a project. Not just Git. But also other VCS like Mercurial, Bazaar. openSUSE and Debian specific packaging, and documentation via wiki edits.

Please read [MEANING.md](MEANING.md) to learn more about what is tracked and how to interpret the information.

## Requirements
The following binaries need to be (optionally) installed:
* `bzr` for Bazaar support
* `git` for git support
* `hg` for Mercurial support
* `osc` for Open Build Service support

## Installation

```
go install github.com/jubalh/gontributions@latest
```

Optionally create the man page:

```
pandoc --standalone --to man doc/gontributions.1.md -o gontributions.1
```

## Configuration
You need to create a json file containing your open source contributions. The format is pretty easy. It is best to create an example configuration file and adapt it.

Create an example json configuration and adapt the example to your needs:

```
gontributions exconf > example_conf.json
vi example_conf.json
```

Get an overview of your open source contributions:

```
gontributions --config example_conf.json
xdg-open output.html
```

Choose another template for your overview

```
gontributions --config gontrib.json --template detailed --output another.html
xdg-open another.html
```

If you don't specify a configuration file it will automatically look for `gontrib.json`.

There are three built-in templates:
- default
- detailed
- fancy

If no template is defined it will use the built-in *default* template.

The user can create his own templates and specify them via `--template`.
Like `--template mine.html`.
If the specified template contains no dot, *gontributions* will look in its built-in templates. If it contains dots it is treated as a path for a user created template.

## Usage
Please read the [USAGE.md](USAGE.md) file for more hints on how to use gontributions.

## Features
Search for commits in:
- [x] Git
- [ ] Subversion
- [x] Mercurial
- [x] Bazaar
- [x] Open Build Service

- [x] support to count Wiki edits
- [x] count Debian Testing changelog entries

Display:
- [x] project name
- [x] description
- [x] project URL
- [x] number of commits/contributions

## Contribute
Feel free to work on [issues](https://github.com/jubalh/gontributions/issues) or implement your own ideas.
To contribute built-in templates, add your HTML file to the `templates/` directory (they are compiled into the binary automatically via `//go:embed`).

## FAQ
**Does it have to be Open Source?**

You could also add private repositories and just publish the finished report. No one will learn about the location of the repos, your precious commits or your username. Still you would have a nice overview of what you did.

Furthermore: if someone deletes a repository you contributed to, you still have your local copy if you use *gontributions* which will count into your contributions report. If we would just query some remote server you don't have any control over it. When it's deleted it's just gone. And your work lost.

**But there is 'GitHub Contributions'!**

Right. There is. But:

- It only displays contributions in a certain timeframe, you have no control over it.
- It works only for GitHub. What about your contributions hosted at GitLab, BitBucket or on sourceforge?
- What about your non-git Contributions? Like wiki edits, subversion commits etc.

**But there is Ohloh/Open Hub!**

Right. There is. But:

- The service hangs often so you need to ping admins to restart the scanning tool.
- You rely on a service you don't have much control over
- See about deleted repos above.

**What else is cool about it?**

Quite a few people use their personal website as their resume.  
With this tool you can add an overview of the work you did and you can adjust the look and feel to the rest of your website.
If you rely on Open Hub it will always look like Open Hub, if you create your own *template* for *gontributions* your report has totally your touch.

**Can I see such a report please?**

Glad you ask. Of course you can!  
Take a look at [mine](http://iodoru.org/gontrib.html).
