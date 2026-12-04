A list of random stuff I'll be making to get a grasp on Go 🐭

![GOPHER](https://go.dev/doc/gopher/gopher5logo.jpg)

RUN go mod init example/demo-app && go build

# NO BUSINESS LIKE GO BUSINESS

Golang is a compiled language similar to Java, C#, C++, etc. As opposed to interpreted languages, we don't need to install the runtime separately at wherever we want to run the application from. Instead the compiled binary consists of the **Go runtime** (think of it as a sidecar) with the **.exe** file that's created. This runtime is responsible for the garbage collection/memory management and other low-level processes needed to run the application efficiently. It's noteworthy that Go compiles faster comparatively to other languages.

Go is a strong and statically typed language meaning we cannot no auto conversions occur when trying to combine data of two different types together (gives a compile time error) and that the data types are explicitly defined alongside the variables and thereafter, different types of data cannot be assigned to it.