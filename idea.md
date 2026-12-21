named scopes. @docs see my docs. 

im thinking i want to do something in boq where we can do the following:

```
let myObject  = env({

     // all members private
     let a = 3;
     let b = 4;

     export myFunc = func() {    // same as "let" but specificly hoists to callablfr from includers

     }
});


// valid:

// some_file.boq

export myObject = env({

    let name = "This is a name";

    let someFunction = func() {
        print("called");
    };



    export someOtherFunction = func() {};

    export somethingElse = "this is mutable externally";

    export setName(name) .... 

    export const PI = 3.14159; // special case of export
});

// env is a new builtin we need to make that takes in some scope and presents us with
// the following behavior, along with export, and "export const" to exxpos symbols
// from said env. 


// myObject.someFunction(); // illegal

```
1 or more string literals, not valid on assignment (expr) and is a builtin we need to make. essentially lua's "do" we go execute, and pull in values, but we only expose the export, just like in the new "env" buitin we need to make
// ---------- 
// some_other_file.boq
```
import("some_file.boq");

myObject.setName("josh"); // valid, myObject was lifted.

// ----- 
```




env and import are related. they "make the same thing" in two different ways

env does it in-line at interp/compile time, and import loads it from file