<div align="center">

![Header](https://capsule-render.vercel.app/api?type=waving&color=0:111827,100:0f766e&height=170&section=header&text=Go%20JSON%20omitempty%20Lab&fontSize=34&fontColor=ffffff&animation=twinkling)

[![Typing](https://readme-typing-svg.demolab.com?font=Fira+Code&weight=600&size=19&pause=1000&color=14B8A6&center=true&vCenter=true&width=650&lines=Small+tool%2C+clear+insight;Local-first+%E2%80%A2+Beginner-friendly)](https://git.io/typing-svg)

![License](https://img.shields.io/github/license/CyberLoop-dev/go-json-omitempty-lab)
![Language](https://img.shields.io/github/languages/top/CyberLoop-dev/go-json-omitempty-lab)
![Stars](https://img.shields.io/github/stars/CyberLoop-dev/go-json-omitempty-lab)
![Last commit](https://img.shields.io/github/last-commit/CyberLoop-dev/go-json-omitempty-lab)

![Project mark](assets/mark.svg)

</div>

## 📖 Overview

A dependency-free Go CLI showing how `encoding/json` handles zero values, nil versus empty collections, pointers, and the `omitempty` struct tag. It prints comparable JSON examples.

## ✨ Features

- 🧪 Compare structs with and without omitempty
- 🧺 Observe nil and empty slices or maps
- 👉 See why a non-nil pointer to an empty value is retained
- 🧾 Print formatted JSON for each case
- ⚙️ Use only the Go standard library

## 🖥️ Demo

No hosted demo is claimed. Run the project locally using the steps below.

## 🚀 Quick Start

```bash
go run .
```

## 🧰 Tech Stack

Go 1.22+ standard library (`encoding/json`).

## 🗂️ Folder Structure

```text
go-json-omitempty-lab/
├── main.go
├── main_test.go
├── go.mod
├── assets/mark.svg
├── .gitignore
├── LICENSE
└── README.md
```

## 🗺️ Roadmap

- [ ] Add more edge-case examples
- [ ] Improve machine-readable output and documentation
- [ ] Expand the automated test fixtures

## 🤝 Contributing

Issues and pull requests are welcome. Keep changes focused, document behavior, and add a regression test for each bug fix.

## 📄 License

Released under the [MIT License](LICENSE).

<div align="center">

![Footer](https://capsule-render.vercel.app/api?type=waving&color=0:0f766e,100:111827&height=110&section=footer&animation=twinkling)

</div>
