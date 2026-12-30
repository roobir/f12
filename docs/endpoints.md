# Endpoints: say what is allowed

The attack filter looks for what is bad. A list of endpoints says what is good: which addresses an app answers to, with which methods,
parameters and content. A site with a list can refuse everything else, so an attack that nobody knows yet has little to reach. The attack
filter still searches what the list allows.

**Protection > Endpoints** has the lists. A site chooses one on its page, under **Endpoints**. The site needs the attack filter for this; it can
be on Learning.

## Getting a list

| Way | Good for |
|---|---|
| **Import OpenAPI** | Apps that describe their interface, often at `/openapi.json` or `/swagger.json`. OpenAPI 3 and Swagger 2, as JSON or YAML |
| **Suggest endpoints from traffic** | Everything else. Switch it on for the site and use the app |
| **Copy** a ready-made list | A start for WordPress, Nextcloud, Forgejo, Grafana, Home Assistant and more |
| **Add list** | By hand, or to complete one of the others |

After an import, F12 says what it could not take over. It never loads a file that the description only links to.

When the app has a new version, open the list and choose **Compare with OpenAPI**. F12 shows which endpoints are new, which the description says
otherwise, and which it does not have. Only new ones are selected at first. A changed endpoint takes over parameters and content from the description,
keeps its note, filter level and rules, and learns again.

### Learning from traffic

F12 writes down addresses, and the names, lengths and types of parameters. **It never writes down a value.** Numbers, UUIDs and long codes in a
path become a placeholder, such as `/orders/{id}`.

Learn only from networks that you trust. Anybody else could send requests that teach F12 what their attack needs. F12 starts with private
networks. If F12 sees all visitors with the address of another proxy, add that one to the trusted proxies first.

**Open the suggestions** on the page of the site shows what was found. Add what belongs to the app. Then use the app some more, until nothing new
comes, and switch the suggestions off.

Suggestions add what is missing in your list, such as a new parameter, a new field in JSON, or more space. They never make it stricter. A value
that does not fit, for example a word where the list has a number, is under **Attacks** while the endpoint is learning. Look there before
you stop learning. In the names of JSON fields, F12 cannot tell a dot from a level: `{"a.b": 1}` looks like `{"a": {"b": 1}}`. Correct such a schema by hand.

## From reporting to refusing

Two settings decide, so that you can go step by step:

1. **Everything that does not fit**, on the site: **Only report** changes nothing for visitors. **Refuse** answers 403.
2. **Learning**, on each endpoint: such an endpoint only reports what does not fit it, also on a site that refuses. New ones start like this.

Requests that do not fit are under **Attacks**, with a link to the list. A site whose attack filter is on Learning still refuses what its list
does not allow, if you choose **Refuse**.

## What an endpoint says

- **Path:** `/users/me` exactly, `/users/{id}` with a placeholder for one part, or `/static/*` for everything below. The most specific one decides.
  Endpoints that differ only in the type of a part, such as `GET /orders/{number}` and `DELETE /orders/{text}`, count as one address.
  The most specific address also decides about methods: with `POST /users/new` and `GET /users/{id}` in the list, `GET /users/new` is refused. Upper and lower case differ.
  Other spellings of an address in the list, such as `/static//admin`, do not count for `/static/*`. **Try an address** shows which endpoint a request belongs to.
- **Methods:** GET also allows HEAD. Browsers ask with OPTIONS before some requests to another site; F12 lets those pass.
- **Parameters** in the path, address, headers or cookies: a type, a smallest and largest length or value, a list of values, or a pattern. A
  pattern for a part of the path is for that part alone, and never covers a slash. Unknown
  parameters in the address are refused, unless you allow them. **Allow tracking parameters in links**, on the list, lets the ones pass that newsletters,
  search engines and social networks add, such as `utm_source` and `fbclid`; the attack filter still searches them. Unknown headers and cookies always pass.
- **Content:** its types and size, a schema for JSON, or the fields of a form. Without content, a request with a body is refused.
- **Fields in base64:** the filter decodes them and searches what is inside. A value that is no base64 is refused.
- **Filter level and rules that are off,** only for this endpoint. A sign-in page can stand level 3 where the rest of the site has 1.

A schema is [JSON Schema](https://json-schema.org) 2020-12, as in OpenAPI 3.1. It has to be complete: references can only point to its own `$defs`.

## Know the limits

- F12 compares content with a schema or the fields of a form only as far as the filter reads: 128 KB, or up to 512 KB with a filter profile. Larger
  content at such an endpoint is refused. Do not give a schema or fields to an endpoint for large uploads.
- Compressed content (`Content-Encoding`) does not fit a schema, because the filter cannot read it.
- Content without a stated length can have at most as much as the filter reads, if the endpoint has a largest size.
- Messages in a WebSocket and gRPC are not compared.
- With the attack filter off, the list does nothing. The site keeps its choice for later.
- The list does not know who may see which order. The app still has to decide that.
- All hosts need F12 0.1.6 or later. F12 says so when you publish.
