# 講習会の企画

まずは講習会の名前を教えてください！

{{ course.name }}

次に、この講習会で扱う内容について教えてください！

{{ course.description }}

この講習会は誰をターゲットにしていますか？

{{ course.target }}

この講習会は何ができるようになることを目指しますか？

{{ course.goal }}

## 入力内容

### [[course.name]]

[[course.description]]

- 対象: [[course.target]]
- 目標: [[course.goal]]

---

# 各所へ連絡しよう！

{{ course.datetime }}

{{ course.location }}

## knoQ

- [ ] knoQに [[course.name]] のページを作成する
- [ ] 講習会の内容を記載する
- [ ] 対象者と受講後のゴールを記載する

## 庶務連絡

```copy
# [[ course.name ]] 開催共有

以下の内容で講習会を開催します。

- 日時: [[ course.datetime ]]
- 場所: [[ course.location ]]
- 対象: [[ course.target ]]

## 内容

[[ course.description ]]

## 受講後のゴール

[[ course.goal ]]

開催準備にあたり、確認事項があればこの投稿への返信をお願いします。
```

- [ ] 庶務連絡を投稿する

## TA募集

```copy
# **[[ course.name ]]のTAを募集します！**

**[[ course.datetime ]]**に **[[ course.location ]]** で開催する講習会のTAを募集します！

[[ course.description ]]

主に講習会全体の準備や、参加者からの質問対応をお願いします。

- 対象: [[ course.target ]]

ご協力いただける方は、この投稿にリアクションをお願いします！
```

- [ ] TA募集を投稿する

---

# 告知する

```copy
# :work-nya.ex-large: [[ course.name ]] :work-moeru-nya.ex-large:

**[[ course.datetime ]]**に **[[ course.location ]]** で**[[ course.name ]]**を実施します！

[[ course.description ]]

- 時間 : **[[ course.datetime ]]**
- 場所 : **[[ course.location ]]**
- 対象 : [[ course.target ]]
- ゴール : [[ course.goal ]]
```

- [ ] 告知文を確認する
- [ ] traQに告知を投稿する
