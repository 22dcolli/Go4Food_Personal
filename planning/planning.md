<!-- ATTENTION: You should also be updating your Pitch document as well.  Changes to scope, goals, etc, plus any new diagrams you have generated. -->

# Go4Food Senior Design Project
## Intermediate Planning Document
31 October 2025

Assel Aljazwe \
Keifer Buss \
Daniel Collins \
Ishita Patel \
Megan Rose

## Minimum Viable Project
The minimum viable project for Go4Food is an application that focuses on expanding the "Food Near Me" functionality from a typical maps application such that users make more informed decisions in less time. This involves not only implementing the components of a typical food finder, including parsing input, scraping the web, and displaying results, but also adding or otherwise modifying components that focus on finding food quickly as opposed to serving the goals of a broader maps application.

Components absolutely essential to the project (in conjunction with the standard Maps functionality) include new filters, intuitive implementation of filter application, a **strongly** intuitive user interface, an application host, a way to achieve webscrapping, and optimal use of the programming languages **Go** for the backend and **React** for the frontend.

## System Components

The Oct. 21 meeting produced a rough [dependency diagram](/photos/component-dependencies.jpg) which should encapsulate most, if not all, of the minimum viable project:

- **Web Hosting**: We intend for this application to be web-based to create greater accessibility to users while keeping the scope manageable (i.e., only one implementation for one medium is required here). Therefore, we need to find a host for our program.
- **Search Functionality**: This is a major portion of the project, and it can be divided into subparts:
    - **Input Parsing**: We do not want to misinterpret what the user wants (do they want a food item? Restaurant name? Filters??)
    - **Web Scraping**: Go4Food cannot function without any data. This data needs to be collected from online public sources automatically. To comply with information collection laws, we will need to include opt-out functionality for entities who wish for Go4Food not to process their data. Currently this will be accomplished in the disclaimer page by stating if entities do not wish to be included in the Web Scraping process to contact us immediately for the opting out process.
    - **Entry Sorting**: Once we obtain a list of restaurants and their menu items, we need to sort the list by how strong of a match it is with the filters and other input parameters.
    - **Display Results**: On the UI side, the program needs to display each place found in its final order. Each displayed result will be a preview that includes the name, preview photo, review score, distance, and allergen warnings. Upon clicking a preview result, the other results will be temporarily hidden in favor of full selected restaurant information.
- **General Optimization**: What would be the point of making a app intended for quicker decisions if the app itself is relatively slow? We need to ensure the code is optimized, and to do that, we are using Go for concurrency-based programming. This may especially help in obtaining and displaying results from search.
- **UI**: Another strong component of the project. While portions of this can be borrowed heavily from standard Maps applications, new components will need to be introduced as we build functionality. To put it bluntly, don't confuse the hungry user. We will use React to (ideally) reduce UI development time.
    - **Prototype Link**: Link to the current Figma prototype for the UI (if viewing and require access, just ask for permission and it will get approved ASAP): [Go4Food](https://www.figma.com/proto/qYH8MzbFLQ9NGVwvVNsypw/Go4-Food-UI?node-id=1-2&t=zunNjInrQ7EbtPAP-0&scaling=contain&content-scaling=fixed&page-id=0%3A1)
- **Map Display**: This would involve using an API of some sort.  
- **Branding**: How do we advertise this program? Would others be able to recognize the program if it goes widespread?

<!-- Now you'll start building out details and context. Your overarching objective is to detail out the design of your solution in enough detail that another group would implement what you wanted.

To that end you need to deliver the following:

A description of your minimum viable project - what is it that you absolutely need (and can) deliver by ~April of 2024
Detailed descriptions and diagrams of your system, sub-systems/components, and expected user interactions
A rough start of mapping out specific tasks (and dependencies between tasks) that need to be completed in order for you to implement the systems and subsystems you have listed in 2
You do not need to assign team members to those tasks yet, but you should be thinking about the constraints, dependencies, and requirements (resources?) needed to complete a task
Bonus/Highly recommended: A Team Contract!  (this would be separate document in planning directory). -->

#
