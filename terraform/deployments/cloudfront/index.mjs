// Runs once per cold start, so we can see which Node.js version Lambda is using
// AWS versions don't obviously match the Node.js versions, so this is useful for debugging
console.log(`Node.js version: ${process.version} (${process.env.AWS_EXECUTION_ENV})`);

export const handler = async (event, context) => {
    console.log('Event: ', JSON.stringify(event, null, 2));
    console.log('Context: ', JSON.stringify(context, null, 2));

    const request = event.Records[0].cf.request;
    const requestUrl = request.uri;

    const regex_ext = "^([^#\\?]+)\\.(atom|chm|css|csv|diff|doc|docx|dot|dxf|eps|gif|gml|html|ico|ics|jpeg|jpg|JPG|js|json|kml|odp|ods|odt|pdf|PDF|png|ppt|pptx|ps|rdf|rtf|sch|txt|wsdl|xls|xlsm|xlsx|xlt|xml|xsd|xslt|zip)([\\?#]+.*)?$";
    const regex_html = "^[^#\\?]+([\\?#]+.*)?$";
    const regex_root = "^\/(.+)"

    // Replace multiple slashes
    let redirectUrl = requestUrl.replace(/([^:])\/\/+/g,'$1/');

    // Requests without document extension, rewrite adding .html
    if ((redirectUrl.match(regex_ext) == null) &&  (redirectUrl.match(regex_root) != null)) {
        const match_html = redirectUrl.match(regex_html);
        redirectUrl =  [match_html[1], '.html', match_html[2]].join('');
    }

    request.uri = redirectUrl;
    return request;
};