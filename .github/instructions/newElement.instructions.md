---
applyTo: "internal/elements/**/*.go"
---

# Creating a new Element implementation

Each element must address the settings and behavior of a specific feature of windows.
Make sure the name tells.

Add the standard header followed by a 2 line short description of the features of the
element implementation.


## Perferred implementation rules

[doc-elements](../../doc/elements.md) provides the guidelines and standard practices for implementing new elements in this project.

In addition to the guidelines provided in the documentation, follow the coding conventions and best practices used throughout the project.

Use the existing libraries in this project. When they cannot be used to implement the required features make suggestions.
Using the GO standard libraries is preferred over using other libraries.

New elements must extend the Base Element.

Keep configuration attributes in the `Config` map.  Makes sure they must not be changed
when running the application.  Keep runtime attributes in the `Values` map.  Makes sure
they can be changed when running the application and are used instead of assumptions or
fix coded values..  The `active` attribute is always a runtime attribute in
`Values["active"]`: `"1"` when active and `"0"` when stopped.  `isActive` mirrors
`active` as a boolean for convenient implementation checks.

Provide a factory function and register it to elements/registry in init().

in case the Base implementation does not cover the required behavior:

* Provide the Set function
* Provide the Start function
* Provide the Loop function
* Provide the State function
* Provide the Stop function

element only uses the Base functionality.


## Add Inline Documentation

Add inline documentation for all functions, methods, and important code sections within the element implementation.
Use Go's standard documentation conventions with comments starting with the name of the function or type.
Ensure that the documentation is clear, concise, and provides enough context for other developers to understand the purpose and usage of the code.

At least provide a 1 line description for each function and method.
For complex functions or methods, provide additional context and usage examples as needed.


## Add Element Documentation file

* Create a documentation file for the element `<name>-element.md` using plain markdown in folder `/doc`.
* Follow the format and style used in other element documentation files.
* Add information about the element, the configuration and runtime attributes.
* Remove redundant documentation, prefer keeping it concise and relevant.
